import type { Profile } from "@/lib/types";

// A screen preview of the PDF. The real PDF is rendered by the API.
export function ResumePreview({ r }: { r: Profile }) {
  const c = r.contact;
  const line1 = [c.location, c.phone, c.email].filter(Boolean).join(" | ");
  const line2 = [c.linkedIn, c.portfolio].filter(Boolean).join(" | ");
  return (
    <article className="paper" aria-label="Resume preview">
      <div className="nm">{c.fullName}</div>
      {r.headline && <div className="hl">{r.headline}</div>}
      {line1 && <div className="ct">{line1}</div>}
      {line2 && <div className="ct">{line2}</div>}
      {r.summary && (<><h3>Summary</h3><p>{r.summary}</p></>)}
      {r.skills?.length > 0 && (<><h3>Skills</h3>{r.skills.map((g) => <p key={g.name}><b>{g.name}:</b> {g.items.join(", ")}</p>)}</>)}
      {r.experience?.length > 0 && (<><h3>Experience</h3>{r.experience.map((e, i) => (
        <div key={i}>
          <div className="row">{e.title}, {e.company} <span>{e.start} – {e.end}</span></div>
          {e.location && <div className="loc">{e.location}</div>}
          <ul>{e.bullets.map((b, j) => <li key={j}>{b}</li>)}</ul>
        </div>
      ))}</>)}
      {r.projects?.length > 0 && (<><h3>Projects</h3>{r.projects.map((p, i) => (
        <div key={i}><div className="row">{p.name}</div><div className="loc">{p.stack.join(", ")}</div><ul>{p.bullets.map((b, j) => <li key={j}>{b}</li>)}</ul></div>
      ))}</>)}
      {r.education?.length > 0 && (<><h3>Education</h3>{r.education.map((e, i) => (
        <div key={i}><div className="row">{e.degree}, {e.school} <span>{e.end}</span></div>{(e.gpa || e.notes.length > 0) && <p>{[e.gpa && `GPA ${e.gpa}`, ...e.notes].filter(Boolean).join(" | ")}</p>}</div>
      ))}</>)}
      {r.additional?.length > 0 && (<><h3>Additional</h3>{r.additional.map((a, i) => <p key={i}>{a}</p>)}</>)}
    </article>
  );
}
