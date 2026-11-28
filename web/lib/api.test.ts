import { afterEach, describe, expect, it, vi } from "vitest";
import { api, ApiError } from "./api";

function mockFetch(status: number, body: unknown) {
  const f = vi.fn().mockResolvedValue(new Response(body === undefined ? null : JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }));
  vi.stubGlobal("fetch", f);
  return f;
}
afterEach(() => vi.unstubAllGlobals());

describe("api", () => {
  it("sends X-AI-Key only when creating a tailoring", async () => {
    const f = mockFetch(201, { id: 1 });
    await api.createTailoring({ company: "VML", title: "Dev", jobDescription: "jd", intensity: "balanced" }, "k-1");
    expect(f.mock.calls[0][1].headers["X-AI-Key"]).toBe("k-1");
    mockFetch(200, []);
    await api.listTailorings();
    const g = (fetch as unknown as ReturnType<typeof vi.fn>);
    expect(g.mock.calls[0][1].headers["X-AI-Key"]).toBeUndefined();
  });
  it("throws ApiError with the server's code", async () => {
    mockFetch(400, { error: { code: "ai_key_invalid", message: "Gemini rejected your key." } });
    const err = await api.createTailoring({ company: "a", title: "b", jobDescription: "c", intensity: "strict" }, "bad").catch((e) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err.code).toBe("ai_key_invalid");
    expect(err.status).toBe(400);
    expect(err.message).toBe("Gemini rejected your key.");
  });
  it("builds the PDF url", () => {
    expect(api.pdfUrl(7)).toBe("/api/tailorings/7/pdf");
  });
});
