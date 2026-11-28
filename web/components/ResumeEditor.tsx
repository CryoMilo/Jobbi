"use client";

import type { Profile } from "@/lib/types";

// Edits the wording of a tailored resume. Names, companies, titles, dates and
// contact details stay read-only: they are verified facts, and the honesty
// check would reject changes to them anyway.
export function ResumeEditor({ value, onChange }: { value: Profile; onChange: (p: Profile) => void }) {
  const set = (patch: Partial<Profile>) => onChange({ ...value, ...patch });
  const lines = (text: string) => text.split(",").map((s) => s.trim()).filter(Boolean);

  return (
    <div className="editor">
      <div className="field">
        <label htmlFor="ed-headline">Headline</label>
        <input id="ed-headline" className="input" value={value.headline} onChange={(e) => set({ headline: e.target.value })} />
      </div>
      <div className="field">
        <label htmlFor="ed-summary">Summary</label>
        <textarea id="ed-summary" className="textarea" style={{ minHeight: 110 }} value={value.summary} onChange={(e) => set({ summary: e.target.value })} />
      </div>
      {value.skills.map((g, i) => (
        <div className="field" key={i}>
          <label htmlFor={`ed-skill-${i}`}>{g.name} (comma-separated)</label>
          <input id={`ed-skill-${i}`} className="input" defaultValue={g.items.join(", ")}
            onBlur={(e) => set({ skills: value.skills.map((x, j) => (j === i ? { ...x, items: lines(e.target.value) } : x)) })} />
        </div>
      ))}
      {value.experience.map((x, i) => (
        <fieldset className="ed-group" key={`e${i}`}>
          <legend>{x.title}, {x.company} <span className="hint">{x.start} – {x.end}</span></legend>
          {x.bullets.map((b, j) => (
            <textarea key={j} aria-label={`${x.company}, line ${j + 1}`} className="textarea ed-line" value={b}
              onChange={(e) => set({ experience: value.experience.map((y, k) => (k === i ? { ...y, bullets: y.bullets.map((z, m) => (m === j ? e.target.value : z)) } : y)) })} />
          ))}
        </fieldset>
      ))}
      {value.projects.map((p, i) => (
        <fieldset className="ed-group" key={`p${i}`}>
          <legend>{p.name}</legend>
          {p.bullets.map((b, j) => (
            <textarea key={j} aria-label={`${p.name}, line ${j + 1}`} className="textarea ed-line" value={b}
              onChange={(e) => set({ projects: value.projects.map((y, k) => (k === i ? { ...y, bullets: y.bullets.map((z, m) => (m === j ? e.target.value : z)) } : y)) })} />
          ))}
        </fieldset>
      ))}
    </div>
  );
}
