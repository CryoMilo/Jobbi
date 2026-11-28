import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { NextButton } from "./NextButton";

describe("NextButton", () => {
  it("renders as the single next step", () => {
    render(<NextButton>Download PDF</NextButton>);
    expect(screen.getByRole("button", { name: "Download PDF" })).toHaveClass("btn-next");
  });
  it("can be disabled", () => {
    render(<NextButton disabled>Download PDF</NextButton>);
    expect(screen.getByRole("button", { name: "Download PDF" })).toBeDisabled();
  });
  it("renders as secondary when not the next step", () => {
    render(<NextButton next={false}>Download PDF</NextButton>);
    expect(screen.getByRole("button", { name: "Download PDF" })).not.toHaveClass("btn-next");
  });
});
