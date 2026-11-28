import type { Intensity } from "@/lib/types";

const notes: Record<Intensity, string> = {
  strict: "Rewords and reorders your existing lines. Uses the job's exact wording only for skills you already have.",
  balanced: "Rewrites your summary and headline toward this job and picks which of your facts to show.",
  stretch: "Frames your transferable experience as strongly as it honestly goes. Still only your confirmed facts.",
};

export function IntensityControl({ value, onChange }: { value: Intensity; onChange: (v: Intensity) => void }) {
  return (
    <div className="card">
      <h2 id="int-h">How hard should Jobbi push?</h2>
      <p className="hint" style={{ margin: "6px 0 16px" }}>Every level only uses facts you confirmed.</p>
      <div className="seg" role="radiogroup" aria-labelledby="int-h">
        {(["strict", "balanced", "stretch"] as Intensity[]).map((v) => (
          <span key={v} style={{ display: "contents" }}>
            <input type="radio" name="intensity" id={`i-${v}`} value={v} checked={value === v} onChange={() => onChange(v)} />
            <label htmlFor={`i-${v}`}>{v[0].toUpperCase() + v.slice(1)}</label>
          </span>
        ))}
      </div>
      <p className="int-note">{notes[value]}</p>
    </div>
  );
}
