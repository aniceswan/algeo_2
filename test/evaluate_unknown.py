"""Calibrate EigenTsar's rejection threshold through the recognition endpoint."""

import argparse
import csv
import hashlib
import io
import json
import math
import os
from pathlib import Path
import re
from urllib.request import Request, urlopen
from zipfile import ZipFile

from PIL import Image


def dataset_subjects(directory, photos_per_subject):
    subjects = {}
    with (directory / "labels.csv").open(newline="") as manifest:
        for row in csv.DictReader(manifest):
            path = Path(row["path"])
            subject = row["subject"]
            if path.is_absolute() or ".." in path.parts or len(path.parts) != 2 or path.parts[0] != subject:
                raise ValueError(f"{directory}: {path} does not match subject {subject}")
            paths = subjects.setdefault(subject, set())
            if path in paths:
                raise ValueError(f"{directory}: duplicate image path {path}")
            paths.add(path)
    if len(subjects) != 50 or any(len(paths) != photos_per_subject for paths in subjects.values()):
        raise ValueError(f"{directory}: expected {photos_per_subject} official photos per subject")
    return subjects


def verify_split_isolation(training_dir, validation_dir):
    def read_split(directory, photos_per_subject):
        declared = set().union(*dataset_subjects(directory, photos_per_subject).values())
        actual = {path.relative_to(directory) for path in directory.glob("*/*")
                  if path.is_file() and path.suffix.lower() in {".jpg", ".jpeg", ".png"}}
        if declared != actual:
            raise ValueError(f"{directory}: images on disk differ from labels.csv")
        hashes = {hashlib.sha256((directory / path).read_bytes()).digest() for path in declared}
        return declared, hashes

    train, train_hashes = read_split(training_dir, 11)
    validation, validation_hashes = read_split(validation_dir, 2)
    if train & validation or train_hashes & validation_hashes:
        raise ValueError("An image occurs in both training and validation")


def known_photos(validation_dir):
    for subject, paths in sorted(dataset_subjects(validation_dir, 2).items()):
        for split, path in zip(("calibration", "test"), sorted(paths)):
            yield split, "known", subject, path.as_posix(), (validation_dir / path).read_bytes()


def unknown_photos(orl_archive):
    pattern = re.compile(r"s([1-9][0-9]*)/([1-9][0-9]*)\.pgm")
    with ZipFile(orl_archive) as archive:
        members = [path for path in archive.namelist() if pattern.fullmatch(path)]
        if set(members) != {f"s{subject}/{photo}.pgm" for subject in range(1, 41) for photo in range(1, 11)}:
            raise ValueError("Expected the original 400 photos in the AT&T ORL archive")
        for path in sorted(members):
            subject = int(pattern.fullmatch(path)[1])
            split = "calibration" if subject <= 20 else "test"
            with Image.open(io.BytesIO(archive.read(path))) as image:
                png = io.BytesIO()
                image.convert("L").save(png, format="PNG")
            yield split, "unknown", f"orl-s{subject}", path.replace(".pgm", ".png"), png.getvalue()


def recognize(base_url, filename, image):
    boundary = "eigentsar-evaluation-upload"
    content_type = "image/png" if filename.endswith(".png") else "image/jpeg"
    header = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="image"; filename="{Path(filename).name}"\r\n'
        f"Content-Type: {content_type}\r\n\r\n"
    )
    body = header.encode() + image + f"\r\n--{boundary}--\r\n".encode()
    request = Request(
        base_url + "/api/recognize",
        data=body,
        headers={"Content-Type": f"multipart/form-data; boundary={boundary}"},
    )
    with urlopen(request, timeout=10) as response:
        result = json.load(response)
    if not result["Recognized"]:
        raise ValueError("Run the experiment with FACE_THRESHOLD=1e9 to collect all nearest labels")
    return result


def score(rows, split, threshold):
    known = [row for row in rows if row["split"] == split and row["group"] == "known"]
    unknown = [row for row in rows if row["split"] == split and row["group"] == "unknown"]
    accepted = [row for row in known if row["distance"] <= threshold]
    rejected = [row for row in unknown if row["distance"] > threshold]
    correct = sum(row["subject"] == row["prediction"] for row in accepted)
    return len(accepted), len(known), correct, len(rejected), len(unknown)


def rank_threshold(rows, threshold):
    _, known, correct, rejected, unknown = score(rows, "calibration", threshold)
    balanced_score = correct * unknown + rejected * known
    return balanced_score, rejected, correct, -threshold


def post_json(base_url, path, payload, token=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    request = Request(base_url + path, json.dumps(payload).encode(), headers)
    with urlopen(request, timeout=10) as response:
        return json.load(response)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--url", default="http://127.0.0.1:8080")
    parser.add_argument("--validation", default="dataset/validation", type=Path)
    parser.add_argument("--training", type=Path, help="Verify the official split on disk before evaluation")
    parser.add_argument("--orl", required=True, type=Path, help="Official AT&T att_faces.zip")
    parser.add_argument("--csv", required=True, type=Path, help="Path for the recorded distances")
    parser.add_argument("--k", action="append", type=int, help="Component count. Repeat to compare values.")
    args = parser.parse_args()
    if args.training:
        verify_split_isolation(args.training, args.validation)
    base_url = args.url.rstrip("/")
    with urlopen(base_url + "/api/status", timeout=10) as response:
        status = json.load(response)
    if status["status"] != "ready" or status["total_images"] != 550:
        raise ValueError("Start from the 550 official training photos and wait for the model")

    token = None
    if args.k:
        email = os.getenv("ADMIN_EMAIL")
        password = os.getenv("ADMIN_PASSWORD")
        if not email or not password:
            parser.error("--k memerlukan ADMIN_EMAIL dan ADMIN_PASSWORD di environment")
        login = post_json(base_url, "/api/auth/login", {"email": email, "password": password})
        token = login["data"]["token"]
    photos = [*known_photos(args.validation), *unknown_photos(args.orl)]

    with args.csv.open("w", newline="") as file:
        fields = ["k", "split", "group", "subject", "file", "prediction", "distance"]
        writer = csv.DictWriter(file, fieldnames=fields, lineterminator="\n")
        writer.writeheader()
        for k in args.k or [status["k"]]:
            if token:
                post_json(base_url, "/api/config", {"k": k}, token)
            rows = []
            for split, group, subject, filename, image in photos:
                result = recognize(base_url, filename, image)
                rows.append({
                    "k": k,
                    "split": split,
                    "group": group,
                    "subject": subject,
                    "file": filename,
                    "prediction": result["Label"],
                    "distance": result["Distance"],
                })
            writer.writerows(rows)
            max_distance = max(row["distance"] for row in rows if row["split"] == "calibration")
            candidates = (step / 10 for step in range(1, math.ceil(max_distance * 10) + 1))
            threshold = max(candidates, key=lambda value: rank_threshold(rows, value))
            print(f"k={k}  FACE_THRESHOLD={threshold}")
            for split in ("calibration", "test"):
                accepted, known, correct, rejected, unknown = score(rows, split, threshold)
                print(f"{split}: known accepted {accepted}/{known}, correct label {correct}/{known}, "
                      f"unknown rejected {rejected}/{unknown}")


if __name__ == "__main__":
    main()
