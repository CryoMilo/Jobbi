import { expect, test } from "@playwright/test";
import fs from "node:fs";
import path from "node:path";

// Runs against `make e2e`: the full stack with JOBBI_AI=fake and a seeded user.
const email = process.env.E2E_EMAIL ?? "e2e@example.com";
const password = process.env.E2E_PASSWORD ?? "e2e-password-1";
const profileJSON = fs.readFileSync(path.join(__dirname, "../../api/testdata/profile_example.json"), "utf8");

test("log in, import profile, tailor, download, see history", async ({ page }) => {
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page).toHaveURL(/\/tailor/);

  await page.getByRole("link", { name: "Profile" }).click();
  await page.getByLabel("Gemini API key").fill("test-key");
  await page.getByRole("button", { name: "Save key" }).click();
  await page.getByLabel("Profile JSON").fill(profileJSON);
  await page.getByLabel("Honesty rules JSON").fill('{"bannedPhrases":["full-stack"],"pageLimit":1}');
  await page.getByRole("button", { name: "Save profile" }).click();
  await expect(page.getByText(/Saved as version \d+\./)).toBeVisible();

  await page.getByRole("link", { name: "Tailor" }).click();
  await page.getByLabel("Company").fill("VML");
  await page.getByLabel("Job title").fill("Digital Platform Developer");
  await page.getByLabel("Job description").fill("Experience with HTML, CSS, Git and React. C# is a plus. Tailwind CSS nice to have.");
  await page.getByRole("button", { name: "Tailor my resume" }).click();
  await expect(page.getByText("Good match")).toBeVisible({ timeout: 60_000 });
  await expect(page.getByText(/The ATS will find \d+ of 6 keywords/)).toBeVisible();

  const [download] = await Promise.all([page.waitForEvent("download"), page.getByRole("link", { name: "Download PDF" }).click()]);
  expect(download.suggestedFilename()).toBe("Mai Chanthara - Resume.pdf");
  const file = await download.path();
  expect(fs.readFileSync(file!).subarray(0, 4).toString()).toBe("%PDF");

  await page.getByRole("link", { name: "History" }).click();
  await expect(page.getByRole("row").filter({ hasText: "VML" }).first()).toBeVisible();
});
