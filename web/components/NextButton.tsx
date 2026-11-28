import type { ButtonHTMLAttributes } from "react";

// The orange "next step" button. Only one per view gets next={true} (DESIGN.md: One Bright Thing).
export function NextButton({ next = true, className = "", ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { next?: boolean }) {
  return <button type="button" {...props} className={`btn ${next ? "btn-next" : ""} ${className}`.trim()} />;
}
