import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "@/lib/api";
import type { TailoringResult } from "@/lib/types";

const apiMock = vi.hoisted(() => ({ createTailoring: vi.fn(), getTailoring: vi.fn(), updateResume: vi.fn(), proofread: vi.fn(), pdfUrl: (id: number) => `/api/tailorings/${id}/pdf` }));
vi.mock("@/lib/api", async (orig) => ({ ...(await orig<typeof import("@/lib/api")>()), api: apiMock }));

const search = vi.hoisted(() => ({ value: "" }));
vi.mock("next/navigation", () => ({ useSearchParams: () => new URLSearchParams(search.value) }));

import TailorPage from "./page";

const resume = {
  contact: { fullName: "Mai Chanthara", location: "Bangkok", phone: "", email: "mai@example.com", linkedIn: "", portfolio: "" },
  headline: "Frontend Developer", summary: "Frontend developer.", skills: [{ name: "Frontend", items: ["React"] }],
  experience: [{ company: "Lotus Leaf", title: "Frontend Developer", location: "Bangkok", start: "Jan 2023", end: "Present", bullets: ["Built React features"] }],
  projects: [], education: [], additional: [], factBank: [],
};

function result(over: Partial<TailoringResult> = {}): TailoringResult {
  return {
    id: 7, resume, pages: 1, violations: [], synonyms: [{ jobTerm: "RESTful APIs", profileSkill: "REST APIs" }],
    fit: { level: "good", reason: "Weakest: C#.", met: [], partial: [], missing: ["C#"], requiredMet: 6, requiredTotal: 7 },
    coverage: { matched: Array.from({ length: 14 }, (_, i) => `K${i}`), missing: ["C#", "PHP", "CI/CD", "Jenkins"], total: 18 },
    ...over,
  };
}

async function fillAndSubmit() {
  await userEvent.type(screen.getByLabelText("Company"), "VML");
  await userEvent.type(screen.getByLabelText("Job title"), "Digital Platform Developer");
  await userEvent.click(screen.getByLabelText("Job description"));
  await userEvent.paste("We need React and C#.");
  await userEvent.click(screen.getByRole("button", { name: "Tailor my resume" }));
}

beforeEach(() => {
  vi.resetAllMocks();
  search.value = "";
  apiMock.pdfUrl = (id: number) => `/api/tailorings/${id}/pdf`;
  localStorage.clear();
  localStorage.setItem("jobbi.aiKey", "k-1");
});

describe("TailorPage", () => {
  it("shows a good result with Download as the only next step", async () => {
    apiMock.createTailoring.mockResolvedValue(result());
    const { container } = render(<TailorPage />);
    await fillAndSubmit();
    expect(await screen.findByText("Good match")).toBeInTheDocument();
    expect(screen.getByText("The ATS will find 14 of 18 keywords")).toBeInTheDocument();
    expect(screen.getByText(/Treated "REST APIs" as "RESTful APIs"/)).toBeInTheDocument();
    const dl = screen.getByRole("link", { name: "Download PDF" });
    expect(dl).toHaveAttribute("href", "/api/tailorings/7/pdf");
    expect(container.querySelectorAll(".btn-next")).toHaveLength(1);
    expect(dl).toHaveClass("btn-next");
    expect(apiMock.createTailoring).toHaveBeenCalledWith(
      { company: "VML", title: "Digital Platform Developer", jobDescription: "We need React and C#.", intensity: "balanced" }, "k-1");
  });

  it("moves the next step to 'Try a different job' on a long shot", async () => {
    apiMock.createTailoring.mockResolvedValue(result({ fit: { level: "long_shot", reason: "Mostly Go backend work.", met: [], partial: [], missing: [], requiredMet: 3, requiredTotal: 9 } }));
    render(<TailorPage />);
    await fillAndSubmit();
    expect(await screen.findByText("Probably skip this one")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Download PDF" })).not.toHaveClass("btn-next");
    expect(screen.getByRole("button", { name: "Try a different job" })).toHaveClass("btn-next");
  });

  it("blocks download when lines need attention", async () => {
    apiMock.createTailoring.mockResolvedValue(result({ violations: [{ section: "headline", line: "Full-Stack Developer", reason: '"full-stack" is on your honesty list' }] }));
    render(<TailorPage />);
    await fillAndSubmit();
    expect(await screen.findByText('"full-stack" is on your honesty list')).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Download PDF" })).toBeDisabled();
  });

  it("shows the key bar when Gemini rejects the key", async () => {
    apiMock.createTailoring.mockRejectedValue(new ApiError(400, "ai_key_invalid", "Gemini rejected your key. Paste a new one."));
    render(<TailorPage />);
    await fillAndSubmit();
    expect(await screen.findByText("Gemini rejected your key. Paste a new one.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Save key" })).toHaveClass("btn-next");
  });

  it("asks for a key before calling the API", async () => {
    localStorage.clear();
    render(<TailorPage />);
    await fillAndSubmit();
    expect(await screen.findByLabelText("Gemini API key")).toBeInTheDocument();
    expect(apiMock.createTailoring).not.toHaveBeenCalled();
  });

  it("explains an over-long job description", async () => {
    apiMock.createTailoring.mockRejectedValue(new ApiError(400, "job_too_long", "That's over 20,000 characters. Paste just the job description."));
    render(<TailorPage />);
    await fillAndSubmit();
    expect(await screen.findByText("That's over 20,000 characters. Paste just the job description.")).toBeInTheDocument();
  });
});

describe("TailorPage editing", () => {
  it("lets you edit a flagged line and unlocks download after the recheck", async () => {
    const flagged = result({ violations: [{ section: "summary", line: "Frontend developer.", reason: '"JSON" isn\'t in your profile' }] });
    apiMock.createTailoring.mockResolvedValue(flagged);
    apiMock.updateResume.mockImplementation(async (_id: number, r: typeof resume) => result({ resume: r }));
    render(<TailorPage />);
    await fillAndSubmit();
    expect(await screen.findByRole("button", { name: "Download PDF" })).toBeDisabled();

    await userEvent.click(screen.getByRole("button", { name: "Edit lines" }));
    const summary = screen.getByLabelText("Summary");
    await userEvent.clear(summary);
    await userEvent.type(summary, "Frontend developer who ships React apps.");
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));

    expect(apiMock.updateResume).toHaveBeenCalledWith(7, expect.objectContaining({ summary: "Frontend developer who ships React apps." }));
    const dl = await screen.findByRole("link", { name: "Download PDF" });
    expect(dl).toHaveClass("btn-next");
    expect(screen.getByText("Frontend developer who ships React apps.")).toBeInTheDocument();
  });

  it("edits a bullet", async () => {
    apiMock.createTailoring.mockResolvedValue(result());
    apiMock.updateResume.mockImplementation(async (_id: number, r: typeof resume) => result({ resume: r }));
    render(<TailorPage />);
    await fillAndSubmit();
    await userEvent.click(await screen.findByRole("button", { name: "Edit lines" }));
    const bullet = screen.getByLabelText("Lotus Leaf, line 1");
    await userEvent.clear(bullet);
    await userEvent.type(bullet, "Built React features for clients");
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    expect(apiMock.updateResume.mock.calls[0][1].experience[0].bullets[0]).toBe("Built React features for clients");
  });

  it("checks spelling with the AI and lists the fixes", async () => {
    apiMock.createTailoring.mockResolvedValue(result());
    apiMock.proofread.mockResolvedValue({ ...result(), changes: ['"devloper" → "developer"'] });
    render(<TailorPage />);
    await fillAndSubmit();
    await userEvent.click(await screen.findByRole("button", { name: "Check spelling" }));
    expect(apiMock.proofread).toHaveBeenCalledWith(7, "k-1");
    expect(await screen.findByText('"devloper" → "developer"')).toBeInTheDocument();
  });

  it("says so when there was nothing to fix", async () => {
    apiMock.createTailoring.mockResolvedValue(result());
    apiMock.proofread.mockResolvedValue({ ...result(), changes: [] });
    render(<TailorPage />);
    await fillAndSubmit();
    await userEvent.click(await screen.findByRole("button", { name: "Check spelling" }));
    expect(await screen.findByText("No spelling mistakes or typos found.")).toBeInTheDocument();
  });
});

describe("TailorPage reopening", () => {
  it("opens a saved tailoring from ?id=", async () => {
    search.value = "id=7";
    apiMock.getTailoring.mockResolvedValue({ ...result({ violations: [{ section: "summary", line: "x", reason: '"JSON" isn\'t in your profile' }] }), company: "VML", title: "Dev", jobDescription: "jd", intensity: "stretch", createdAt: "2026-11-28T09:00:00Z" });
    render(<TailorPage />);
    expect(await screen.findByText('"JSON" isn\'t in your profile')).toBeInTheDocument();
    expect(apiMock.getTailoring).toHaveBeenCalledWith(7);
    expect(screen.getByLabelText("Company")).toHaveValue("VML");
    expect(screen.getByRole("button", { name: "Edit lines" })).toBeInTheDocument();
  });
});
