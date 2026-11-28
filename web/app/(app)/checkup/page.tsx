"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ResumePreview } from "@/components/ResumePreview";
import { api, ApiError } from "@/lib/api";
import { aiKey } from "@/lib/aiKey";
import type { CheckupAnswer, CheckupQuestion, HonestyRules, Profile } from "@/lib/types";

type Stage = "upload" | "reading" | "questions" | "building" | "review" | "saved";

const bubbles: Record<Stage, string> = {
  upload: "Upload your resume and I'll ask a few quick questions, so I never say anything about you that isn't true.",
  reading: "Reading your resume…",
  questions: "Pick the answer that's true. You can change any of them later.",
  building: "Putting your answers into your profile…",
  review: "Here's your master resume. Every tailored resume starts from this.",
  saved: "All set! Paste a job and I'll tailor this for it.",
};

export default function CheckupPage() {
  const [hasKey, setHasKey] = useState<boolean | null>(null);
  const [stage, setStage] = useState<Stage>("upload");
  const [file, setFile] = useState<File | null>(null);
  const [error, setError] = useState("");
  const [profile, setProfile] = useState<Profile | null>(null);
  const [questions, setQuestions] = useState<CheckupQuestion[]>([]);
  const [answers, setAnswers] = useState<CheckupAnswer[]>([]);
  const [i, setI] = useState(0);
  const [result, setResult] = useState<{ profile: Profile; rules: HonestyRules } | null>(null);
  const [version, setVersion] = useState(0);

  useEffect(() => setHasKey(!!aiKey.get()), []);

  async function read() {
    const key = aiKey.get();
    if (!file || !key) return;
    setError("");
    setStage("reading");
    try {
      const r = await api.checkupParse(file, key);
      setProfile(r.profile);
      setQuestions(r.questions);
      setAnswers(r.questions.map((q) => ({ question: q.text, chosen: [], other: "" })));
      setI(0);
      setStage(r.questions.length ? "questions" : "building");
      if (!r.questions.length) await build(r.profile, []);
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Couldn't read your resume. Is Jobbi running?");
      setStage("upload");
    }
  }

  async function build(p: Profile, a: CheckupAnswer[]) {
    const key = aiKey.get();
    if (!key) return;
    setError("");
    setStage("building");
    try {
      setResult(await api.checkupFinish(p, a, key));
      setStage("review");
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Couldn't build your profile.");
      setStage("questions");
    }
  }

  async function save() {
    if (!result) return;
    setError("");
    try {
      const r = await api.putProfile(result.profile);
      await api.putRules(result.rules);
      setVersion(r.version);
      setStage("saved");
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Couldn't save your profile.");
    }
  }

  function setAnswer(patch: Partial<CheckupAnswer>) {
    setAnswers((all) => all.map((a, k) => (k === i ? { ...a, ...patch } : a)));
  }

  function toggle(label: string, multi: boolean) {
    const a = answers[i];
    setAnswer({ chosen: multi ? (a.chosen.includes(label) ? a.chosen.filter((x) => x !== label) : [...a.chosen, label]) : [label] });
  }

  const q = questions[i];
  const a = answers[i];
  const mascot = stage === "reading" || stage === "building" ? "thinking" : stage === "saved" || stage === "review" ? "happy" : "idle";

  return (
    <main className="checkup">
      <aside className="guide">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src={`/mascot/${mascot}.svg`} alt="" />
        <p className="bubble">{bubbles[stage]}</p>
      </aside>

      <section>
        {stage === "upload" && (
          <div className="card step" style={{ display: "grid", gap: 18 }}>
            <h1>Resume check-up</h1>
            <p className="hint">Upload the resume you use today. Jobbi reads it, asks 4 to 10 questions about anything that could be stretched, then builds your master profile and honesty rules.</p>
            {hasKey === false ? (
              <p className="alert">Add your Gemini key on the <Link href="/profile#key">Profile page</Link> first. The check-up uses it to read your resume.</p>
            ) : (<>
              <div className="field">
                <label htmlFor="resume-file">Your resume (PDF or Word)</label>
                <input id="resume-file" className="input" type="file" accept=".pdf,.docx,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
                  onChange={(e) => setFile(e.target.files?.[0] ?? null)} />
              </div>
              {error && <p className="alert" role="alert">{error}</p>}
              <div><button type="button" className="btn btn-next" disabled={!file} onClick={read}>Read my resume</button></div>
            </>)}
          </div>
        )}

        {(stage === "reading" || stage === "building") && (
          <div className="card thinking" aria-live="polite">
            <strong>{stage === "reading" ? "Reading your resume and writing your questions…" : "Building your profile from your answers…"}</strong>
            <span className="hint">This usually takes under a minute.</span>
          </div>
        )}

        {stage === "questions" && q && a && (<>
          <div className="progress">
            <p className="num">Step {i + 1} of {questions.length}</p>
            <div className="track" aria-hidden>{questions.map((_, k) => <i key={k} className={k < i ? "done" : k === i ? "now" : ""} />)}</div>
          </div>
          <form className="card step" onSubmit={(e) => e.preventDefault()}>
            <span className="chip">{q.topic}</span>
            <h1 id="q" style={{ marginTop: 14 }}>{q.text}</h1>
            {q.quote && <p className="quote">{q.quote}</p>}
            <fieldset className="opts" aria-labelledby="q">
              {q.options.map((o) => (
                <label className="opt" key={o.label}>
                  <input type={q.multi ? "checkbox" : "radio"} name={q.id} checked={a.chosen.includes(o.label)} onChange={() => toggle(o.label, q.multi)} />
                  <div><strong>{o.label}</strong>{o.hint && <span>{o.hint}</span>}</div>
                </label>
              ))}
            </fieldset>
            <label className="sr" htmlFor="other">Other answer</label>
            <input id="other" className="input" style={{ marginTop: 10 }} placeholder="Other: type your own answer" value={a.other} onChange={(e) => setAnswer({ other: e.target.value })} />
            {error && <p className="alert" role="alert" style={{ marginTop: 16 }}>{error}</p>}
            <div className="step-actions">
              <button type="button" className="btn" disabled={i === 0} onClick={() => setI(i - 1)}>Back</button>
              {i < questions.length - 1
                ? <button type="button" className="btn btn-next" onClick={() => setI(i + 1)}>Next</button>
                : <button type="button" className="btn btn-next" onClick={() => profile && build(profile, answers)}>Build my profile</button>}
            </div>
          </form>
        </>)}

        {stage === "review" && result && (
          <div className="stack">
            <div className="card" style={{ display: "grid", gap: 12 }}>
              <h2>Your honesty rules</h2>
              <ul className="rules-list">
                <li><b>Never say:</b> {result.rules.bannedPhrases?.length ? result.rules.bannedPhrases.join(", ") : "nothing banned"}</li>
                <li><b>Familiar only (skills list, never in bullets):</b> {Object.entries(result.rules.skillConfidence ?? {}).filter(([, c]) => c === "familiar").map(([s]) => s).join(", ") || "none"}</li>
                {(result.rules.contextFacts ?? []).map((f) => <li key={f}>{f}</li>)}
                <li><b>Length:</b> {result.rules.pageLimit === 2 ? "up to two pages" : "one page"}</li>
              </ul>
              {error && <p className="alert" role="alert">{error}</p>}
              <div style={{ display: "flex", gap: 10, flexWrap: "wrap" }}>
                <button type="button" className="btn btn-next" onClick={save}>Save as my master profile</button>
                <button type="button" className="btn" onClick={() => { setStage("questions"); setI(0); }}>Change my answers</button>
              </div>
            </div>
            <div className="card rcard"><div className="rbody" style={{ paddingBottom: 28 }}><ResumePreview r={result.profile} /></div></div>
          </div>
        )}

        {stage === "saved" && (
          <div className="card step" style={{ display: "grid", gap: 16 }}>
            <h1>Saved as version {version}.</h1>
            <p className="hint">Your profile and honesty rules are ready. You can fine-tune them any time on the Profile page.</p>
            <div><Link className="btn btn-next" href="/tailor">Tailor my first resume</Link></div>
          </div>
        )}
      </section>
    </main>
  );
}
