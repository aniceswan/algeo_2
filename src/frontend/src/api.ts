export interface Subject {
  nama: string;
  alamat: string[];
}

export interface ModelStatus {
  k: number;
  max_k: number;
  total_images: number;
  threshold: number;
  manual_threshold: boolean;
  status: "ready" | "updating" | "error";
  error?: string;
}

export interface MatchResult {
  Label: string;
  MatchedPath: string;
  Distance: number;
  Threshold: number;
  Recognized: boolean;
}

export interface EigenfaceGalleryData {
  mean_face: string;
  eigenfaces: Array<{ component: number; singular_value: number; image: string }>;
}

interface ApiEnvelope<T> {
  status: string;
  data: T;
  message?: string;
}

export class ApiError extends Error {
  constructor(readonly status: number, message: string) {
    super(message);
  }
}

async function request<T>(path: string, init: RequestInit = {}, token?: string): Promise<T> {
  const headers = new Headers(init.headers);
  if (token) headers.set("Authorization", `Bearer ${token}`);
  const response = await fetch(path, { ...init, headers });
  const isJson = response.headers.get("content-type")?.includes("application/json");
  const body = isJson ? await response.json() : await response.text();
  if (!response.ok) {
    const message = typeof body === "string" ? body.trim() : body?.message;
    throw new ApiError(response.status, message || `Permintaan gagal (${response.status}).`);
  }
  return body as T;
}

function jsonPost(data: object): RequestInit {
  return { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(data) };
}

function imageForm(images: File[], subject?: string) {
  const form = new FormData();
  for (const image of images) form.append("image", image);
  if (subject !== undefined) form.set("subject", subject);
  return { method: "POST", body: form };
}

export const api = {
  async login(email: string, password: string) {
    const { data } = await request<ApiEnvelope<{ token: string }>>("/api/auth/login", jsonPost({ email, password }));
    return data.token;
  },
  async me(token: string) {
    const { data } = await request<ApiEnvelope<{ username: string }>>("/api/auth/me", {}, token);
    return data;
  },
  status: () => request<ModelStatus>("/api/status"),
  subjects: () => request<Subject[]>("/api/subjects"),
  async eigenfaces() {
    const { data } = await request<ApiEnvelope<EigenfaceGalleryData>>("/api/eigenfaces");
    return data;
  },
  recognize: (image: File) => request<MatchResult>("/api/recognize", imageForm([image])),
  config: (k: number, threshold: number | null, token: string) =>
    request<ModelStatus>("/api/config", jsonPost({ k, threshold }), token),
  add: (subject: string, images: File[], token: string) =>
    request<{ message: string; uploaded: number; expected_total_images: number }>(
      "/api/dataset", imageForm(images, subject), token),
};

export function messageOf(error: unknown) {
  return error instanceof Error ? error.message : "Terjadi kesalahan. Coba lagi.";
}
