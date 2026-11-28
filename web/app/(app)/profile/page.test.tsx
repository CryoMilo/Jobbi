import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "@/lib/api";

const apiMock = vi.hoisted(() => ({
  getProfile: vi.fn(), putProfile: vi.fn(), getRules: vi.fn(), putRules: vi.fn(),
}));
vi.mock("@/lib/api", async (orig) => ({ ...(await orig<typeof import("@/lib/api")>()), api: apiMock }));

import ProfilePage from "./page";

beforeEach(() => {
  vi.resetAllMocks();
  localStorage.clear();
  apiMock.getProfile.mockResolvedValue({ version: 1, profile: { contact: { fullName: "Mai" } } });
  apiMock.getRules.mockResolvedValue({ bannedPhrases: [] });
});

async function typeProfile(text: string) {
  const box = await screen.findByLabelText("Profile JSON");
  await userEvent.clear(box);
  await userEvent.click(box);
  await userEvent.paste(text);
}

describe("ProfilePage", () => {
  it("rejects invalid JSON without calling the API", async () => {
    render(<ProfilePage />);
    await typeProfile("{nope");
    await userEvent.click(screen.getByRole("button", { name: "Save profile" }));
    expect(await screen.findByText("That isn't valid JSON.")).toBeInTheDocument();
    expect(apiMock.putProfile).not.toHaveBeenCalled();
  });

  it("shows the server's validation message", async () => {
    apiMock.putProfile.mockRejectedValue(new ApiError(400, "invalid_profile", "contact.fullName is required"));
    render(<ProfilePage />);
    await typeProfile('{"contact":{}}');
    await userEvent.click(screen.getByRole("button", { name: "Save profile" }));
    expect(await screen.findByText("contact.fullName is required")).toBeInTheDocument();
  });

  it("shows the new version after saving", async () => {
    apiMock.putProfile.mockResolvedValue({ version: 2 });
    apiMock.putRules.mockResolvedValue(undefined);
    render(<ProfilePage />);
    await typeProfile('{"contact":{"fullName":"Mai"}}');
    await userEvent.click(screen.getByRole("button", { name: "Save profile" }));
    expect(await screen.findByText("Saved as version 2.")).toBeInTheDocument();
  });

  it("leaves the rules box empty when no rules are saved yet", async () => {
    apiMock.getRules.mockResolvedValue({ bannedPhrases: null, skillConfidence: null, contextFacts: null, synonyms: null, pageLimit: 0 });
    render(<ProfilePage />);
    await screen.findByDisplayValue(/"fullName": "Mai"/);
    expect(screen.getByLabelText("Honesty rules JSON")).toHaveValue("");
  });

  it("shows saved rules", async () => {
    apiMock.getRules.mockResolvedValue({ bannedPhrases: ["full-stack"], skillConfidence: null, contextFacts: null, synonyms: null, pageLimit: 1 });
    render(<ProfilePage />);
    expect(await screen.findByDisplayValue(/full-stack/)).toBeInTheDocument();
  });

  it("saves the Gemini key in this browser", async () => {
    render(<ProfilePage />);
    await userEvent.type(await screen.findByLabelText("Gemini API key"), "AIza-test");
    await userEvent.click(screen.getByRole("button", { name: "Save key" }));
    await waitFor(() => expect(localStorage.getItem("jobbi.aiKey")).toBe("AIza-test"));
  });
});
