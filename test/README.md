# Pengujian Unknown Face

Eksperimen memakai 550 citra training Georgia Tech sesuai `dataset/train/labels.csv`. Kueri dikenal terdiri dari 100 citra validation resmi. Untuk setiap subjek, citra pertama menurut urutan nama dipakai untuk memilih ambang dan `k` bawaan. Citra kedua dipakai untuk menguji setelan terpilih.

Kueri asing terdiri dari 400 citra *The Database of Faces* milik **AT&T Laboratories Cambridge (ORL)**. Subjek ORL 1–20 dipakai untuk memilih ambang dan subjek 21–40 untuk uji terpisah. Berkas PGM dari arsip resmi dikonversi menjadi PNG tanpa perubahan dimensi, lalu dikirim ke `POST /api/recognize` seperti unggahan biasa. [Sumber dataset AT&T Laboratories Cambridge](https://www.cl.cam.ac.uk/research/dtg/attarchive/facedatabase.html)

Pilih ambang dengan menguji kelipatan 0,1 pada split kalibrasi. Skornya adalah rata-rata proporsi wajah dikenal yang diterima dengan label benar dan proporsi wajah asing yang ditolak. Jika skornya seri, utamakan penolakan wajah asing, lalu jumlah label benar, lalu ambang lebih kecil. Dari nilai `k` yang diuji, `75` memberi skor kalibrasi tertinggi. Program memakai interpolasi linier di antara nilai `k` yang diuji dan mempertahankan ambang terakhir di atas `k = 549`. Data awal pada `k = 50` tersedia di [unknown-face-results.csv](unknown-face-results.csv).

| Setelan | Split | Wajah dikenal diterima | Label dikenal benar dari seluruh split | Wajah asing ditolak |
| --- | --- | ---: | ---: | ---: |
| `k=50`, ambang `5.6` | Kalibrasi | 45/50 (90%) | 38/50 (76%) | 197/200 (98,5%) |
| `k=50`, ambang `5.6` | Uji terpisah | 43/50 (86%) | 39/50 (78%) | 187/200 (93,5%) |
| `k=75`, ambang `6.1` | Kalibrasi | 45/50 (90%) | 41/50 (82%) | 197/200 (98,5%) |
| `k=75`, ambang `6.1` | Uji terpisah | 44/50 (88%) | 40/50 (80%) | 185/200 (92,5%) |

ORL berbeda dari Georgia Tech dalam pencahayaan, sudut, dan format sumber. Angka ini mengukur dua split tersebut. Untuk mengevaluasi kondisi penggunaan lain, siapkan citra yang sesuai kondisi tersebut dan kalibrasi ulang apabila `k` atau dataset training berubah.

## Ulangi eksperimen

Siapkan dataset resmi, Docker Compose, Python 3, dan Pillow. Jalankan dari root repositori setelah mengisi `.env` seperti pada [README](../README.md). Direktori sementara dipakai agar unggahan sebelumnya di dataset lokal tetap terpisah dari eksperimen.

```sh
study_dir=$(mktemp -d)
python3 - "$study_dir" <<'PY'
import csv
from pathlib import Path
import shutil
import sys

source = Path("dataset/train")
with (source / "labels.csv").open(newline="") as file:
    for row in csv.DictReader(file):
        target = Path(sys.argv[1]) / "train" / row["path"]
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source / row["path"], target)
shutil.copy2(source / "labels.csv", Path(sys.argv[1]) / "train" / "labels.csv")
PY
curl --fail --location \
  https://www.cl.cam.ac.uk/research/dtg/attarchive/pub/data/att_faces.zip \
  --output "$study_dir/att_faces.zip"
export DATASET_PATH="$study_dir" APP_PORT=18083 FACE_THRESHOLD=1e9
docker compose -p eigentsar-unknown up -d --build --wait
python3 test/evaluate_unknown.py \
  --url http://127.0.0.1:18083 --training "$study_dir/train" --validation dataset/validation \
  --orl "$study_dir/att_faces.zip" --csv "$study_dir/unknown-face.csv"
docker compose -p eigentsar-unknown down
```

Untuk membandingkan beberapa komponen, jalankan skrip ketika container masih aktif. Tambahkan `--k 50 --k 75` atau ulangi opsi `--k` untuk nilai lain. Ekspor `ADMIN_EMAIL` dan `ADMIN_PASSWORD` sesuai akun pada container eksperimen sebelum menjalankannya.

Opsi `--training` memeriksa jumlah citra per subjek, kecocokan folder dengan manifest, dan tumpang tindih path atau isi file antar-split. Model tetap mengambil data latih dari `train/`.

Setelan `1e9` di container eksperimen memungkinkan pengumpulan jarak dan label terdekat sebelum menerapkan calon ambang. Jalankan Compose dari shell baru tanpa override tersebut untuk kembali ke ambang yang mengikuti `k`.

## Kasus uji manual

- Pilih salah satu foto dari training, misalnya `dataset/train/s37/s37_09.jpg`, untuk memeriksa pencocokan dengan foto referensi yang sama.
- Gunakan [plain.png](fixtures/plain.png) untuk memeriksa tampilan **Tidak dikenali** pada gambar polos.
- Gunakan [invalid.jpg](fixtures/invalid.jpg) untuk memeriksa pesan format gambar yang tidak valid.
