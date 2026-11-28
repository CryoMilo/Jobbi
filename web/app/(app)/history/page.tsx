"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import type { TailoringSummary } from "@/lib/types";

const labels = { strong: "Strong match", good: "Good match", stretch: "Worth a stretch", long_shot: "Long shot" };

function date(iso: string) {
  return new Date(iso).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" });
}

export default function HistoryPage() {
  const [rows, setRows] = useState<TailoringSummary[] | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    api.listTailorings().then(setRows).catch(() => setError("Couldn't load your history. Is Jobbi running?"));
  }, []);

  return (
    <main className="page" style={{ maxWidth: 1120 }}>
      <div className="hist-head">
        <h1>Your tailored resumes</h1>
        {rows && rows.length > 0 && <p className="hint num">{rows.length} job{rows.length === 1 ? "" : "s"} · {rows.filter((r) => r.fitLevel !== "long_shot").length} worth applying</p>}
        <Link className="btn btn-next" href="/tailor">Tailor for a new job</Link>
      </div>
      {error && <p className="alert" role="alert">{error}</p>}
      {rows && rows.length === 0 && (
        <section className="card empty">
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src="/mascot/idle.svg" alt="" />
          <h2 style={{ fontSize: 22, marginTop: 12 }}>No tailored resumes yet</h2>
          <p>Paste a job you&apos;re interested in and I&apos;ll show you how well you fit before you spend time on it.</p>
        </section>
      )}
      {rows && rows.length > 0 && (
        <section className="card list" aria-label="Saved tailorings">
          <table>
            <thead><tr><th>Job</th><th>Verdict</th><th>Keywords</th><th className="c-int">Intensity</th><th className="c-date">Tailored</th><th className="c-act"><span className="sr">Actions</span></th></tr></thead>
            <tbody className="num">
              {rows.map((r) => (
                <tr key={r.id}>
                  <td><Link className="co" href={`/tailor?id=${r.id}`}>{r.company}</Link><div className="role">{r.title}</div></td>
                  <td><span className={`v ${r.fitLevel}`}>{labels[r.fitLevel] ?? r.fitLevel}</span></td>
                  <td><b>{r.matched}/{r.total}</b></td>
                  <td className="muted c-int">{r.intensity[0].toUpperCase() + r.intensity.slice(1)}</td>
                  <td className="muted c-date">{date(r.createdAt)}</td>
                  <td className="c-act">
                    {r.blocked ? <Link className="btn" href={`/tailor?id=${r.id}`} title="Some lines failed the honesty check. Open it to edit them.">Needs edits</Link> : <a className="icon-btn" href={api.pdfUrl(r.id)} download aria-label={`Download PDF for ${r.company}`}>
                      <svg className="i" viewBox="0 0 24 24" aria-hidden><path d="M12 4v11m0 0l-4.5-4.5M12 15l4.5-4.5M5 19.5h14" /></svg>
                    </a>}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}
    </main>
  );
}
