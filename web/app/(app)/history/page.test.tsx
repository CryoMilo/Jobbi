import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

const apiMock = vi.hoisted(() => ({ listTailorings: vi.fn(), pdfUrl: (id: number) => `/api/tailorings/${id}/pdf` }));
vi.mock("@/lib/api", async (orig) => ({ ...(await orig<typeof import("@/lib/api")>()), api: apiMock }));

import HistoryPage from "./page";

beforeEach(() => vi.resetAllMocks());

describe("HistoryPage", () => {
  it("lists tailorings newest first", async () => {
    apiMock.listTailorings.mockResolvedValue([
      { id: 2, company: "VML", title: "Digital Platform Developer", intensity: "balanced", fitLevel: "good", matched: 14, total: 18, createdAt: "2026-11-28T09:00:00Z" },
      { id: 1, company: "SCB TechX", title: "Software Engineer", intensity: "balanced", fitLevel: "long_shot", matched: 6, total: 21, blocked: true, createdAt: "2026-11-24T09:00:00Z" },
    ]);
    render(<HistoryPage />);
    const rows = await screen.findAllByRole("row");
    expect(rows[1]).toHaveTextContent("VML");
    expect(rows[1]).toHaveTextContent("Good match");
    expect(rows[1]).toHaveTextContent("14/18");
    expect(rows[2]).toHaveTextContent("Long shot");
    expect(screen.getAllByRole("link", { name: /Download PDF/ })[0]).toHaveAttribute("href", "/api/tailorings/2/pdf");
    expect(screen.getAllByRole("link", { name: /Download PDF/ })).toHaveLength(1);
    expect(rows[2]).toHaveTextContent("Needs edits");
    expect(screen.getByRole("link", { name: "Needs edits" })).toHaveAttribute("href", "/tailor?id=1");
    expect(screen.getByRole("link", { name: "VML" })).toHaveAttribute("href", "/tailor?id=2");
  });

  it("shows the empty state", async () => {
    apiMock.listTailorings.mockResolvedValue([]);
    render(<HistoryPage />);
    expect(await screen.findByText("No tailored resumes yet")).toBeInTheDocument();
  });
});
