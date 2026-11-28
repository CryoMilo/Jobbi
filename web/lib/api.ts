import type { CheckupAnswer, CheckupQuestion, CreateTailoring, HonestyRules, Profile, TailoringDetail, TailoringResult, TailoringSummary } from "./types";

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string) {
    super(message);
    this.name = "ApiError";
  }
}

async function request<T>(method: string, path: string, body?: unknown, headers: Record<string, string> = {}): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: "same-origin",
    headers: { "Content-Type": "application/json", ...headers },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  return parse<T>(res);
}

async function parse<T>(res: Response): Promise<T> {
  const text = await res.text();
  const data = text ? JSON.parse(text) : undefined;
  if (!res.ok) {
    const e = data?.error ?? {};
    throw new ApiError(res.status, e.code ?? "unknown", e.message ?? "Something went wrong.");
  }
  return data as T;
}

export const api = {
  login: (email: string, password: string) => request<void>("POST", "/api/auth/login", { email, password }),
  logout: () => request<void>("POST", "/api/auth/logout"),
  me: () => request<{ email: string }>("GET", "/api/me"),
  getProfile: () => request<{ version: number; profile: Profile }>("GET", "/api/profile"),
  putProfile: (p: Profile) => request<{ version: number }>("PUT", "/api/profile", p),
  getRules: () => request<HonestyRules>("GET", "/api/honesty-rules"),
  putRules: (r: HonestyRules) => request<void>("PUT", "/api/honesty-rules", r),
  createTailoring: (body: CreateTailoring, key: string) => request<TailoringResult>("POST", "/api/tailorings", body, { "X-AI-Key": key }),
  listTailorings: () => request<TailoringSummary[]>("GET", "/api/tailorings"),
  getTailoring: (id: number) => request<TailoringDetail>("GET", `/api/tailorings/${id}`),
  updateResume: (id: number, resume: Profile) => request<TailoringResult>("PUT", `/api/tailorings/${id}/resume`, resume),
  proofread: (id: number, key: string) => request<TailoringResult & { changes: string[] }>("POST", `/api/tailorings/${id}/proofread`, undefined, { "X-AI-Key": key }),
  checkupParse: async (file: File, key: string) => {
    const form = new FormData();
    form.append("resume", file);
    const res = await fetch("/api/checkup/parse", { method: "POST", credentials: "same-origin", headers: { "X-AI-Key": key }, body: form });
    return parse<{ profile: Profile; questions: CheckupQuestion[] }>(res);
  },
  checkupFinish: (profile: Profile, answers: CheckupAnswer[], key: string) =>
    request<{ profile: Profile; rules: HonestyRules }>("POST", "/api/checkup/finish", { profile, answers }, { "X-AI-Key": key }),
  pdfUrl: (id: number) => `/api/tailorings/${id}/pdf`,
};
