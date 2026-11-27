import { useEffect, useState } from "react";
import { api, ApiError, messageOf, type ModelStatus, type Subject } from "./api";
import { EigenfaceGallery } from "./EigenfaceGallery";
import { Login, type Session } from "./Login";
import { AddData, Gallery, Recognize } from "./pages";

type Screen = "home" | "recognize" | "add" | "eigenfaces";
const navigation: Array<[Screen, string]> = [
  ["home", "Beranda"],
  ["recognize", "Pengenalan"],
  ["add", "Tambah Data"],
];
const storageKey = "eigentsar.session";

function storedToken() {
  try {
    return sessionStorage.getItem(storageKey);
  } catch {
    return null;
  }
}

function rememberToken(token: string | null) {
  try {
    if (token) sessionStorage.setItem(storageKey, token);
    else sessionStorage.removeItem(storageKey);
  } catch {
    // The session still works in memory when browser storage is unavailable.
  }
}

export function App() {
  const [session, setSession] = useState<Session | null>(null);
  const [checking, setChecking] = useState(() => Boolean(storedToken()));
  const [signInMessage, setSignInMessage] = useState("");
  const [screen, setScreen] = useState<Screen>("home");
  const [status, setStatus] = useState<ModelStatus | null>(null);
  const [subjects, setSubjects] = useState<Subject[] | null>(null);
  const [galleryError, setGalleryError] = useState("");
  const [statusError, setStatusError] = useState("");

  useEffect(() => {
    const token = storedToken();
    if (!token) return;
    let active = true;
    void api.me(token).then(({ username }) => {
      if (active) setSession({ token, username, animate: false });
    }).catch(() => {
      if (active) rememberToken(null);
    }).finally(() => {
      if (active) setChecking(false);
    });
    return () => { active = false; };
  }, []);

  const totalImages = status?.total_images;
  useEffect(() => {
    let active = true;
    void api.subjects().then((items) => {
      if (!active) return;
      setSubjects(items);
      setGalleryError("");
    }).catch((error: unknown) => {
      if (active) setGalleryError(messageOf(error));
    });
    return () => { active = false; };
  }, [totalImages]);

  useEffect(() => {
    if (!session) return;
    let active = true;
    let timer: number | undefined;
    async function poll() {
      try {
        const next = await api.status();
        if (!active) return;
        setStatus(next);
        setStatusError("");
      } catch (error) {
        if (active) setStatusError(messageOf(error));
      } finally {
        if (active) timer = window.setTimeout(poll, 1000);
      }
    }
    void poll();
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [session]);

  function signOut(message = "") {
    rememberToken(null);
    setSession(null);
    setStatus(null);
    setScreen("home");
    setSignInMessage(message);
  }

  function acceptSession(next: Session) {
    rememberToken(next.token);
    setSignInMessage("");
    setSession(next);
  }

  function mutationError(error: unknown) {
    if (error instanceof ApiError && error.status === 401) {
      signOut("Sesi berakhir. Masuk kembali untuk melanjutkan.");
    }
    return messageOf(error);
  }

  const activeTab = screen === "eigenfaces" ? "home" : screen;

  return (
    <div id="eigentsar-editorial">
      {checking ? <p className="et-session-loading" role="status">Memeriksa sesi…</p> :
        !session ? <Login portraits={subjects ?? []} message={signInMessage} onSession={acceptSession} /> :
          <div className={session.animate ? "et-app-reveal" : ""}>
            <header className="et-header">
              <button className="et-brand" type="button" onClick={() => setScreen("home")}>EigenTsar</button>
              <nav className="et-nav" aria-label="Navigasi EigenTsar">
                {navigation.map(([page, name]) => (
                  <button type="button" key={page}
                    aria-current={page === activeTab ? "page" : undefined}
                    onClick={() => setScreen(page)}>
                    {name}
                  </button>
                ))}
              </nav>
              <div className="et-account">
                <span className="et-identity">{session.username}</span>
                <button className="et-action et-quiet et-sign-out" type="button" onClick={() => signOut()}>Keluar</button>
              </div>
            </header>
            <main className="et-main">
              {statusError && <p className="et-error" role="alert">{statusError}</p>}
              {screen === "home" && (
                <Gallery subjects={subjects} error={galleryError}
                  onEigenfaces={() => setScreen("eigenfaces")} onRecognize={() => setScreen("recognize")} />
              )}
              {screen === "eigenfaces" && (
                <EigenfaceGallery status={status} onBack={() => setScreen("home")} />
              )}
              {screen === "recognize" && (
                <Recognize subjects={subjects ?? []} status={status} token={session.token}
                  onConfig={setStatus} onError={mutationError} />
              )}
              {screen === "add" && (
                <AddData subjects={subjects ?? []} status={status} token={session.token} onError={mutationError} />
              )}
            </main>
          </div>}
    </div>
  );
}
