import { afterEach, describe, expect, it, vi } from "vitest";
import { aiKey } from "./aiKey";

afterEach(() => { vi.restoreAllMocks(); localStorage.clear(); });

describe("aiKey", () => {
  it("stores and reads the key", () => {
    aiKey.set("abc");
    expect(aiKey.get()).toBe("abc");
    aiKey.clear();
    expect(aiKey.get()).toBeNull();
  });
  it("returns null when storage throws", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => { throw new Error("blocked"); });
    expect(aiKey.get()).toBeNull();
  });
});
