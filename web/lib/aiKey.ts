// The Gemini key lives only in this browser. Every access is guarded because
// storage can be blocked (private mode, disabled site data).
const KEY = "jobbi.aiKey";

export const aiKey = {
  get(): string | null {
    try { return localStorage.getItem(KEY); } catch { return null; }
  },
  set(k: string) {
    try { localStorage.setItem(KEY, k.trim()); } catch { /* storage unavailable */ }
  },
  clear() {
    try { localStorage.removeItem(KEY); } catch { /* storage unavailable */ }
  },
};
