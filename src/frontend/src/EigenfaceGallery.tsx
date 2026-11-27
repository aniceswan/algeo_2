import { useEffect, useState } from "react";
import { api, messageOf, type EigenfaceGalleryData, type ModelStatus } from "./api";

const singularValue = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 5 });

export function EigenfaceGallery({ status, onBack }: {
  status: ModelStatus | null;
  onBack: () => void;
}) {
  const [gallery, setGallery] = useState<EigenfaceGalleryData | null>(null);
  const [error, setError] = useState("");
  const k = status?.k;
  const totalImages = status?.total_images;

  useEffect(() => {
    let active = true;
    void api.eigenfaces().then((next) => {
      if (!active) return;
      setGallery(next);
      setError("");
    }).catch((err: unknown) => {
      if (active) setError(messageOf(err));
    });
    return () => { active = false; };
  }, [k, totalImages]);

  return (
    <section aria-labelledby="eigenface-title">
      <div className="et-page-heading et-page-toolbar">
        <div>
          <h1 id="eigenface-title">Galeri Eigenfaces</h1>
          {status && <p>Model aktif · k = {k} · {totalImages} citra latih</p>}
        </div>
        <button className="et-action et-quiet" type="button" onClick={onBack}>Kembali ke galeri subjek</button>
      </div>
      {error && <p className="et-error" role="alert">{error}</p>}
      {!gallery && !error && <p role="status">Memuat eigenfaces…</p>}
      {status?.status === "updating" && <p role="status">Menampilkan model sebelumnya selama pelatihan ulang.</p>}
      {gallery && (
        <div className="et-eigenface-grid">
          <figure>
            <img src={gallery.mean_face} alt="Mean face model aktif" />
            <figcaption><strong>Mean face</strong></figcaption>
          </figure>
          {gallery.eigenfaces.map((item) => (
            <figure key={item.component}>
              <img src={item.image} alt={"Eigenface komponen " + item.component} />
              <figcaption>
                <strong>Komponen {item.component}</strong>
                <small>Singular value {singularValue.format(item.singular_value)}</small>
              </figcaption>
            </figure>
          ))}
        </div>
      )}
    </section>
  );
}
