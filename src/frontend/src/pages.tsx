import { useEffect, useId, useState, type FormEvent } from "react";
import { Search } from "lucide-react";
import { api, messageOf, type MatchResult, type ModelStatus, type Subject } from "./api";

type GalleryMode = "grid" | "list" | "portrait";
const modes: Array<[GalleryMode, string]> = [["grid", "Kisi"], ["list", "Daftar"], ["portrait", "Potret"]];
const distance = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 5 });

export function Gallery({ subjects, error, onEigenfaces, onRecognize }: {
  subjects: Subject[] | null;
  error: string;
  onEigenfaces: () => void;
  onRecognize: () => void;
}) {
  const [mode, setMode] = useState<GalleryMode>("grid");
  const [query, setQuery] = useState("");
  const [index, setIndex] = useState(0);
  const images = subjects?.reduce((total, subject) => total + subject.alamat.length, 0) ?? 0;
  const matched = subjects?.filter(({ nama }) => nama.toLowerCase().includes(query.trim().toLowerCase())) ?? [];
  const position = Math.max(0, Math.min(index, matched.length - 1));
  const selected = matched[position];

  return (
    <section aria-labelledby="gallery-title">
      <div className="et-page-heading et-page-toolbar">
        <div>
          <h1 id="gallery-title">Galeri subjek</h1>
          {subjects && <p>{subjects.length} subjek · {images} citra latih</p>}
        </div>
        <div className="et-gallery-links">
          <button className="et-action et-secondary" type="button" onClick={onEigenfaces}>Galeri Eigenfaces</button>
          <button className="et-action et-quiet et-gallery-cta" type="button" onClick={onRecognize}>Coba pengenalan</button>
        </div>
      </div>
      <section className="et-gallery" aria-label="Daftar subjek">
        <div className="et-gallery-toolbar">
          <label className="et-search">
            <Search size={15} aria-hidden="true" />
            <span className="et-sr-only">Cari subjek</span>
            <input type="search" placeholder="Cari subjek" value={query}
              onChange={(event) => { setQuery(event.target.value); setIndex(0); }} />
          </label>
          <div className="et-view-options" role="group" aria-label="Tampilan galeri">
            {modes.map(([value, label]) =>
              <button type="button" key={value} aria-pressed={mode === value} onClick={() => setMode(value)}>{label}</button>,
            )}
          </div>
          <p aria-live="polite">{query.trim() && subjects && matched.length + " dari " + subjects.length + " subjek"}</p>
        </div>
        {error && <p className="et-error" role="alert">{error}</p>}
        {!subjects && !error && <p role="status">Memuat galeri…</p>}
        {subjects && !matched.length && <p className="et-empty">Subjek tidak ditemukan.</p>}
        {mode === "portrait" && selected && (
          <section className="et-portrait-view" aria-label="Lihat potret subjek">
            <figure>
              <figcaption aria-live="polite">{selected.nama} · {selected.alamat.length} citra latih</figcaption>
              <img src={selected.alamat[0]} alt={"Foto subjek " + selected.nama} />
            </figure>
            <div className="et-portrait-controls">
              <button className="et-action et-secondary" type="button" disabled={position === 0}
                onClick={() => setIndex(position - 1)}>Sebelumnya</button>
              <span>{position + 1} / {matched.length}</span>
              <button className="et-action et-secondary" type="button" disabled={position === matched.length - 1}
                onClick={() => setIndex(position + 1)}>Berikutnya</button>
            </div>
          </section>
        )}
        {mode !== "portrait" && (
          <div className="et-subject-grid" data-view={mode}>
            {matched.map(({ nama, alamat }) => (
              <figure className="et-subject" key={nama}>
                <img src={alamat[0]} alt={"Foto subjek " + nama} loading="lazy" />
                <figcaption><strong>{nama}</strong><small>{alamat.length} citra latih</small></figcaption>
              </figure>
            ))}
          </div>
        )}
        <footer className="et-gallery-footer">Georgia Tech Face Database</footer>
      </section>
    </section>
  );
}

function FilePicker({ disabled, multiple, onChange }: {
  disabled?: boolean;
  multiple?: boolean;
  onChange: (files: File[]) => void;
}) {
  const id = useId();
  return (
    <div className="et-file-control">
      <input className="et-sr-only" id={id} type="file" accept="image/jpeg,image/png" disabled={disabled} multiple={multiple}
        onChange={(event) => {
          const next = Array.from(event.currentTarget.files ?? []);
          if (next.length) onChange(next);
          event.currentTarget.value = "";
        }} />
      <label className="et-action et-secondary" htmlFor={id}>{multiple ? "Pilih beberapa foto" : "Pilih foto JPEG atau PNG"}</label>
    </div>
  );
}

function Preview({ file, caption }: { file: File; caption: string }) {
  const [url, setURL] = useState("");
  useEffect(() => {
    const next = URL.createObjectURL(file);
    setURL(next);
    return () => URL.revokeObjectURL(next);
  }, [file]);
  return (
    <figure className="et-upload-preview">
      {url && <img src={url} alt={caption} />}
      <figcaption>{file.name}</figcaption>
    </figure>
  );
}

function ModelConfig({ status, token, onUpdate, onError }: {
  status: ModelStatus | null;
  token: string;
  onUpdate: (next: ModelStatus) => void;
  onError: (error: unknown) => string;
}) {
  const [draft, setDraft] = useState("");
  const [custom, setCustom] = useState("");
  const [manual, setManual] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const activeK = status?.k;
  const activeThreshold = status?.threshold;
  const activeManual = status?.manual_threshold;
  const disabled = !status || busy || status.status === "updating";
  useEffect(() => {
    if (activeK !== undefined) setDraft(String(activeK));
  }, [activeK]);
  useEffect(() => {
    setManual(activeManual ?? false);
    setCustom(activeThreshold === undefined ? "" : String(activeThreshold));
  }, [activeManual, activeThreshold]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!status || status.status === "updating" || busy) return;
    const value = Number(draft);
    if (!Number.isInteger(value) || value < 1 || value > status.max_k) {
      setError("Masukkan bilangan bulat antara 1 dan " + status.max_k + ".");
      return;
    }
    const threshold = manual ? Number(custom) : null;
    if (threshold !== null && (!Number.isFinite(threshold) || threshold <= 0)) {
      setError("Masukkan ambang berupa angka positif.");
      return;
    }
    setError("");
    setBusy(true);
    try {
      onUpdate(await api.config(value, threshold, token));
    } catch (err) {
      setError(onError(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <form className="et-model-config" onSubmit={submit}>
      <div className="et-model-fields">
        <label>Komponen k<input type="number" min={1} max={status?.max_k} value={draft}
          onChange={(event) => setDraft(event.target.value)} disabled={disabled} /></label>
        <label>Mode ambang<select value={manual ? "manual" : "auto"} disabled={disabled}
          onChange={(event) => setManual(event.target.value === "manual")}>
          <option value="auto">Otomatis</option>
          <option value="manual">Manual</option>
        </select></label>
        {manual && <label>Ambang manual<input type="number" step="any" min={0} value={custom}
          onChange={(event) => setCustom(event.target.value)} required disabled={disabled} /></label>}
      </div>
      <p className="et-panel-note">{activeThreshold === undefined ? "" : "Ambang aktif · " + distance.format(activeThreshold)}</p>
      <button className="et-action et-secondary" type="submit" disabled={disabled}>{busy ? "Menerapkan…" : "Terapkan"}</button>
      {error && <p className="et-error" role="alert">{error}</p>}
    </form>
  );
}

export function Recognize({ subjects, status, token, onConfig, onError }: {
  subjects: Subject[];
  status: ModelStatus | null;
  token: string;
  onConfig: (next: ModelStatus) => void;
  onError: (error: unknown) => string;
}) {
  const [file, setFile] = useState<File | null>(null);
  const [result, setResult] = useState<MatchResult | null>(null);
  const [busy, setBusy] = useState(false);
  const [loadingSample, setLoadingSample] = useState(false);
  const [error, setError] = useState("");
  const sample = (subjects.find(({ nama }) => nama === "s37") ?? subjects[0])?.alamat[0];

  function choose(next: File) {
    setFile(next);
    setResult(null);
    setError("");
  }

  async function loadSample() {
    if (!sample) return;
    setLoadingSample(true);
    setError("");
    try {
      const response = await fetch(sample);
      if (!response.ok) throw new Error("Foto dataset tidak bisa dibuka.");
      const blob = await response.blob();
      choose(new File([blob], "foto-dataset" + (blob.type === "image/png" ? ".png" : ".jpg"), { type: blob.type }));
    } catch (err) {
      setError(messageOf(err));
    } finally {
      setLoadingSample(false);
    }
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!file || busy || loadingSample) return;
    setError("");
    setResult(null);
    setBusy(true);
    try {
      setResult(await api.recognize(file));
    } catch (err) {
      setError(messageOf(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <section aria-labelledby="recognize-title">
      <div className="et-page-heading et-page-toolbar">
        <div>
          <h1 id="recognize-title">Pengenalan wajah</h1>
          <p>{status?.status === "updating" ? "Model sebelumnya aktif selama pelatihan ulang." : status ? "Model aktif · k = " + status.k : "Memuat status model…"}</p>
        </div>
        <ModelConfig status={status} token={token} onUpdate={(next) => { onConfig(next); setResult(null); }} onError={onError} />
      </div>
      <div className="et-workspace">
        <form className="et-panel" onSubmit={submit}>
          <h2>Citra kueri</h2>
          {file ? <Preview file={file} caption="Pratinjau citra kueri" /> :
            <div className="et-file-placeholder et-query-placeholder"><span>Pilih foto wajah</span><small>JPEG atau PNG</small></div>}
          <div className="et-actions">
            <FilePicker disabled={busy || loadingSample} onChange={([image]) => choose(image)} />
            {sample && <button className="et-action et-quiet" type="button" disabled={busy || loadingSample}
              onClick={loadSample}>{loadingSample ? "Memuat foto…" : "Pakai foto dataset"}</button>}
          </div>
          {error && <p className="et-error" role="alert">{error}</p>}
          <button className="et-action et-primary et-main-action" type="submit" disabled={!file || busy || loadingSample}>
            {busy ? "Mencocokkan citra…" : "Kenali wajah"}
          </button>
        </form>
        <section className="et-panel" aria-labelledby="match-title">
          <h2 id="match-title">Hasil pencocokan</h2>
          <div className="et-match-content" aria-live="polite">
            {result ? (
              <>
                {result.MatchedPath && (
                  <figure className="et-upload-preview">
                    <img src={result.MatchedPath} alt={"Citra pembanding subjek " + result.Label} />
                    <figcaption>Citra pembanding</figcaption>
                  </figure>
                )}
                <dl className="et-result">
                  <div><dt>Status</dt><dd>{result.Recognized ? "Dikenali" : "Tidak dikenali"}</dd></div>
                  <div><dt>Subjek</dt><dd>{result.Recognized ? result.Label : "—"}</dd></div>
                  <div><dt>Jarak Euclidean</dt><dd>{distance.format(result.Distance)}</dd></div>
                  <div><dt>Ambang</dt><dd>{distance.format(result.Threshold)}</dd></div>
                </dl>
              </>
            ) : (
              <div className="et-file-placeholder">{busy ? "Mencocokkan citra…" : "Menunggu kueri"}</div>
            )}
          </div>
        </section>
      </div>
    </section>
  );
}

export function AddData({ subjects, status, token, onError }: {
  subjects: Subject[];
  status: ModelStatus | null;
  token: string;
  onError: (error: unknown) => string;
}) {
  const [selected, setSelected] = useState<string | null>(null);
  const [newSubject, setNewSubject] = useState("");
  const [files, setFiles] = useState<File[]>([]);
  const [sending, setSending] = useState(false);
  const [expected, setExpected] = useState<number | null>(null);
  const [error, setError] = useState("");
  const label = selected === "" ? newSubject.trim() : selected;
  const completed = expected !== null && status?.status === "ready" && status.total_images >= expected;
  const training = status?.status === "updating" || (expected !== null && !completed && status?.status !== "error");

  function choose(next: File[]) {
    const batch = [...files, ...next];
    const mib = 1024 * 1024;
    if (batch.length > 20 || batch.some((file) => file.size > 12 * mib) ||
      batch.reduce((total, file) => total + file.size, 0) >= 64 * mib) {
      setError("Pilih maksimal 20 foto, 12 MiB per foto, dan total di bawah 64 MiB.");
      return;
    }
    setFiles(batch);
    setError("");
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!files.length || !status || sending || training) return;
    if (!label) {
      setError("Pilih atau isi label subjek.");
      return;
    }
    setSending(true);
    setError("");
    try {
      const response = await api.add(label, files, token);
      setExpected(response.expected_total_images);
      setFiles([]);
    } catch (err) {
      setError(onError(err));
    } finally {
      setSending(false);
    }
  }

  return (
    <section aria-labelledby="add-title">
      <div className="et-page-heading">
        <h1 id="add-title">Tambah data wajah</h1>
        <p>Pilih hingga 20 foto JPEG atau PNG untuk satu subjek.</p>
      </div>
      <div className="et-workspace">
        <form className="et-panel" onSubmit={submit}>
          <h2>Subjek dan citra</h2>
          <label className="et-field">
            <span>Subjek tujuan</span>
            <select required value={selected === null ? "" : selected === "" ? "new" : "subject:" + selected}
              disabled={training || sending} onChange={(event) => {
                const value = event.currentTarget.value;
                setSelected(value === "new" ? "" : value.slice("subject:".length));
              }}>
              <option value="" disabled>Pilih subjek</option>
              {subjects.map(({ nama }) => <option key={nama} value={"subject:" + nama}>{nama}</option>)}
              <option value="new">Subjek baru</option>
            </select>
          </label>
          {selected === "" && (
            <label className="et-field">
              <span>Label subjek baru</span>
              <input required maxLength={80} value={newSubject} placeholder="Misalnya s51" disabled={training || sending}
                onChange={(event) => setNewSubject(event.target.value)} />
            </label>
          )}
          {files.length > 0 && <ul className="et-upload-list" aria-label="Foto terpilih">
            {files.map((file, index) => (
              <li key={file.name + "-" + file.lastModified + "-" + index}>
                <Preview file={file} caption={"Pratinjau " + file.name} />
                <button className="et-action et-quiet" type="button" disabled={training || sending}
                  aria-label={"Hapus " + file.name} onClick={() => {
                    setFiles(files.filter((_, position) => position !== index));
                    setError("");
                  }}>Hapus</button>
              </li>
            ))}
          </ul>}
          <div className="et-add-actions">
            <FilePicker multiple disabled={training || sending} onChange={choose} />
          </div>
          {error && <p className="et-error" role="alert">{error}</p>}
          <button className="et-action et-primary et-main-action" type="submit"
            disabled={!files.length || !label || !status || training || sending}>
            {sending ? "Mengunggah…" : files.length ? "Simpan " + files.length + " foto dan latih ulang" : "Simpan dan latih ulang"}
          </button>
        </form>
        <section className="et-panel" aria-labelledby="job-title">
          <h2 id="job-title">Pembaruan model</h2>
          <div className="et-job-state" role="status">
            {training ? "Model sedang dilatih ulang" : completed ? "Model baru siap digunakan" :
              status?.status === "error" ? status.error || "Pembaruan gagal" : "Menunggu unggahan"}
          </div>
          {training && <progress aria-label="Model sedang dilatih ulang" />}
          {status && <p className="et-panel-note">{status.total_images} citra pada model aktif · k = {status.k}</p>}
        </section>
      </div>
    </section>
  );
}
