import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const apiMock = vi.hoisted(() => ({ checkupParse: vi.fn(), checkupFinish: vi.fn(), putProfile: vi.fn(), putRules: vi.fn() }));
vi.mock("@/lib/api", async (orig) => ({ ...(await orig<typeof import("@/lib/api")>()), api: apiMock }));

import CheckupPage from "./page";

const profile = {
  contact: { fullName: "Mai Chanthara", location: "Bangkok", phone: "", email: "", linkedIn: "", portfolio: "" },
  headline: "Frontend Developer", summary: "Builds React apps.", skills: [{ name: "Frontend", items: ["React"] }],
  experience: [{ company: "Noodle Bar", title: "Founder & Technical Lead", location: "Bangkok", start: "Mar 2021", end: "Dec 2022", bullets: ["Built ordering app"] }],
  projects: [], education: [], additional: [], factBank: [],
};
const questions = [
  { id: "q1", topic: "Reality check", text: "Did you lead other developers?", quote: "Founder & Technical Lead", multi: false,
    options: [{ label: "Yes, I led a team", hint: "We'll keep it" }, { label: "No, I built it myself", hint: "We'll use a solo title" }] },
  { id: "q2", topic: "Target roles", text: "What jobs are you applying for?", quote: "", multi: true,
    options: [{ label: "Frontend Developer", hint: "" }, { label: "QA Engineer", hint: "" }] },
];

async function upload() {
  const file = new File(["PK..."], "resume.docx", { type: "application/vnd.openxmlformats-officedocument.wordprocessingml.document" });
  await userEvent.upload(screen.getByLabelText("Your resume (PDF or Word)"), file);
  await userEvent.click(screen.getByRole("button", { name: "Read my resume" }));
  return file;
}

beforeEach(() => {
  vi.resetAllMocks();
  localStorage.clear();
  localStorage.setItem("jobbi.aiKey", "k-1");
});

describe("CheckupPage", () => {
  it("asks for a key before uploading", async () => {
    localStorage.clear();
    render(<CheckupPage />);
    expect(screen.getByText(/Add your Gemini key/)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Read my resume" })).not.toBeInTheDocument();
  });

  it("walks through the questions, builds the profile and saves it", async () => {
    apiMock.checkupParse.mockResolvedValue({ profile, questions });
    const fixed = { ...profile, experience: [{ ...profile.experience[0], title: "Founder & Web Developer" }] };
    apiMock.checkupFinish.mockResolvedValue({ profile: fixed, rules: { bannedPhrases: ["technical lead"], skillConfidence: { "Node.js": "familiar" }, contextFacts: [], synonyms: [], pageLimit: 1 } });
    apiMock.putProfile.mockResolvedValue({ version: 1 });
    apiMock.putRules.mockResolvedValue(undefined);
    render(<CheckupPage />);
    const file = await upload();
    expect(apiMock.checkupParse).toHaveBeenCalledWith(file, "k-1");

    expect(await screen.findByText("Did you lead other developers?")).toBeInTheDocument();
    expect(screen.getByText("Step 1 of 2")).toBeInTheDocument();
    await userEvent.click(screen.getByLabelText(/No, I built it myself/));
    await userEvent.click(screen.getByRole("button", { name: "Next" }));

    expect(screen.getByText("What jobs are you applying for?")).toBeInTheDocument();
    await userEvent.click(screen.getByLabelText(/Frontend Developer/));
    await userEvent.type(screen.getByLabelText("Other answer"), "Web Developer");
    await userEvent.click(screen.getByRole("button", { name: "Build my profile" }));

    expect(apiMock.checkupFinish).toHaveBeenCalledWith(profile, [
      { question: "Did you lead other developers?", chosen: ["No, I built it myself"], other: "" },
      { question: "What jobs are you applying for?", chosen: ["Frontend Developer"], other: "Web Developer" },
    ], "k-1");
    expect(await screen.findByText(/Founder & Web Developer/)).toBeInTheDocument();
    expect(screen.getByText(/technical lead/)).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Save as my master profile" }));
    expect(apiMock.putProfile).toHaveBeenCalledWith(fixed);
    expect(apiMock.putRules).toHaveBeenCalledWith(expect.objectContaining({ bannedPhrases: ["technical lead"] }));
    expect(await screen.findByText(/Saved as version 1/)).toBeInTheDocument();
  });

  it("goes back to the previous question", async () => {
    apiMock.checkupParse.mockResolvedValue({ profile, questions });
    render(<CheckupPage />);
    await upload();
    await userEvent.click(await screen.findByLabelText(/No, I built it myself/));
    await userEvent.click(screen.getByRole("button", { name: "Next" }));
    await userEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(screen.getByLabelText(/No, I built it myself/)).toBeChecked();
  });
});
