import { useEffect, useState, type FormEvent } from "react";
import { api, ApiError, messageOf, type Subject } from "./api";

const mobileScreen = "(max-width: 640px)";

export interface Session {
  token: string;
  username: string;
  animate: boolean;
}

export function Login({ portraits, message, onSession }: {
  portraits: Subject[];
  message: string;
  onSession: (session: Session) => void;
}) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [visible, setVisible] = useState(false);
  const [busy, setBusy] = useState(false);
  const [entering, setEntering] = useState(false);
  const [error, setError] = useState("");
  const [showPortraits, setShowPortraits] = useState(() => !window.matchMedia(mobileScreen).matches);

  useEffect(() => {
    const screen = window.matchMedia(mobileScreen);
    const updatePortraits = () => setShowPortraits(!screen.matches);
    updatePortraits();
    screen.addEventListener("change", updatePortraits);
    return () => screen.removeEventListener("change", updatePortraits);
  }, []);

  const photos = showPortraits ? portraits
    .filter(({ nama }) => /^s(?:0[1-9]|[1-4]\d|50)$/.test(nama))
    .flatMap(({ alamat }) => alamat.slice(0, 1))
    .slice(0, 18) : [];

  function motionLane(column: number) {
    return Array.from({ length: 6 }, (_, slot) => photos[(slot * 3 + column) % photos.length]);
  }

  async function signIn(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    setError("");
    setBusy(true);
    try {
      const token = await api.login(email.trim(), password);
      const { username } = await api.me(token);
      const animate = !window.matchMedia(mobileScreen).matches &&
        !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      if (animate) {
        setEntering(true);
        await new Promise<void>((resolve) => window.setTimeout(resolve, 840));
      }
      onSession({ token, username, animate });
    } catch (err) {
      setError(err instanceof ApiError && err.status === 401 ? "Email atau kata sandi salah." : messageOf(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="et-auth" aria-labelledby="et-auth-title">
      <div className="et-auth-content">
        <div className="et-brand">EigenTsar</div>
        <div className="et-auth-fields">
          <h1 id="et-auth-title">Masuk ke EigenTsar</h1>
          <form className="et-auth-form" onSubmit={signIn}>
            <label htmlFor="et-email">Email</label>
            <input id="et-email" type="email" name="email" value={email} placeholder="nama@contoh.id"
              required autoComplete="username" disabled={busy} onChange={(event) => setEmail(event.target.value)} />
            <label htmlFor="et-password">Kata sandi</label>
            <div className="et-password">
              <input id="et-password" type={visible ? "text" : "password"} name="password"
                autoComplete="current-password" value={password} required disabled={busy}
                onChange={(event) => setPassword(event.target.value)} />
              <button type="button" aria-controls="et-password" disabled={busy} onClick={() => setVisible(!visible)}>
                {visible ? "Sembunyikan" : "Tampilkan"}
              </button>
            </div>
            {(error || message) && <p className="et-error" role="alert">{error || message}</p>}
            <button type="submit" className="et-action et-primary et-login-action" disabled={busy}>
              {busy ? "Memeriksa akun…" : "Masuk"}
            </button>
          </form>
        </div>
      </div>
      {photos.length > 0 && (
        <div className="et-auth-visual">
          <div className="et-motion-window" aria-hidden="true">
            {[0, 1, 2].map((column) => (
              <div className="et-motion-lane" key={column}>
                {[0, 1].map((copy) => (
                  <div className="et-motion-segment" key={copy}>
                    {motionLane(column).map((photo, i) => <img key={i} src={photo} alt="" />)}
                  </div>
                ))}
              </div>
            ))}
          </div>
        </div>
      )}
      {entering && showPortraits && (
        <div className="et-login-transition" role="status">
          <div className="et-login-contact-sheet" aria-hidden="true">
            {photos.slice(0, 5).map((photo) => <img key={photo} src={photo} alt="" />)}
          </div>
          <p>Menyiapkan galeri…</p>
        </div>
      )}
    </section>
  );
}
