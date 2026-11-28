"use client";

import { useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";
import { AtsCard } from "@/components/AtsCard";
import { IntensityControl } from "@/components/IntensityControl";
import { NextButton } from "@/components/NextButton";
import { ResumeEditor } from "@/components/ResumeEditor";
import { ResumePreview } from "@/components/ResumePreview";
import { VerdictCard } from "@/components/VerdictCard";
import { api, ApiError } from "@/lib/api";
import { aiKey } from "@/lib/aiKey";
import type { Intensity, Profile, TailoringResult } from "@/lib/types";

type Tab = "job" | "resume" | "check";

// useSearchParams needs a Suspense boundary in Next.js 15 builds.
export default function TailorPage() {
  return <Suspense><Tailor /></Suspense>;
}

function Tailor() {
  const params = useSearchParams();
  const [company, setCompany] = useState("");
  const [title, setTitle] = useState("");
  const [jd, setJd] = useState("");
  const [intensity, setIntensity] = useState<Intensity>("balanced");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [keyProblem, setKeyProblem] = useState<"" | "missing" | "invalid">("");
  const [newKey, setNewKey] = useState("");
  const [result, setResult] = useState<TailoringResult | null>(null);
  const [tab, setTab] = useState<Tab>("resume");
  const [draft, setDraft] = useState<Profile | null>(null); // non-null while editing
  const [changes, setChanges] = useState<string[] | null>(null);
  const [saving, setSaving] = useState(false);

  // /tailor?id=N reopens a saved tailoring (from History) so it can be edited or downloaded.
  const openId = Number(params.get("id")) || 0;
  useEffect(() => {
    if (!openId) return;
    api.getTailoring(openId).then((t) => {
      setResult(t);
      setCompany(t.company); setTitle(t.title); setJd(t.jobDescription); setIntensity(t.intensity);
    }).catch(() => setError("Couldn't open that tailored resume."));
  }, [openId]);

  async function tailor() {
    setError("");
    const key = aiKey.get();
    if (!key) { setKeyProblem("missing"); return; }
    if (!company.trim() || !title.trim() || !jd.trim()) { setError("Add the company, job title and job description."); return; }
    setBusy(true);
    setResult(null);
    try {
      setResult(await api.createTailoring({ company, title, jobDescription: jd, intensity }, key));
      setKeyProblem("");
      setTab("check");
    } catch (e) {
      if (e instanceof ApiError && (e.code === "ai_key_invalid" || e.code === "ai_key_missing")) {
        setKeyProblem("invalid");
        setError(e.message);
      } else {
        setError(e instanceof ApiError ? e.message : "Couldn't reach Jobbi. Is it running?");
      }
    } finally {
      setBusy(false);
    }
  }

  function saveKey() {
    if (!newKey.trim()) return;
    aiKey.set(newKey);
    setNewKey("");
    setKeyProblem("");
    setError("");
    window.dispatchEvent(new Event("jobbi:key"));
  }

  async function saveEdits() {
    if (!result || !draft) return;
    setSaving(true);
    setError("");
    try {
      setResult(await api.updateResume(result.id, draft));
      setDraft(null);
      setChanges(null);
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Couldn't save your edits.");
    } finally {
      setSaving(false);
    }
  }

  async function checkSpelling() {
    if (!result) return;
    const key = aiKey.get();
    if (!key) { setKeyProblem("missing"); return; }
    setSaving(true);
    setError("");
    try {
      const r = await api.proofread(result.id, key);
      setResult(r);
      setChanges(r.changes);
    } catch (e) {
      if (e instanceof ApiError && (e.code === "ai_key_invalid" || e.code === "ai_key_missing")) {
        setKeyProblem("invalid");
        setError(e.message);
      } else {
        setError(e instanceof ApiError ? e.message : "Couldn't check spelling.");
      }
    } finally {
      setSaving(false);
    }
  }

  function tryAnother() {
    setResult(null);
    setCompany(""); setTitle(""); setJd("");
    setTab("job");
  }

  const longShot = result?.fit.level === "long_shot";
  const blocked = (result?.violations.length ?? 0) > 0;
  // One bright thing: the key bar, else the long-shot verdict, else Download, else Tailor.
  const tailorIsNext = !result && !keyProblem;
  const downloadIsNext = !!result && !longShot && !blocked && !keyProblem && !draft;

  return (
    <main className="page">
      {keyProblem && (
        <div className="keyfix" role="alert">
          <div className="keyfix-text">
            {keyProblem === "missing" ? <><strong>Add your Gemini key.</strong> It stays in this browser.</> : <strong>{error}</strong>}
          </div>
          <label className="sr" htmlFor="newkey">Gemini API key</label>
          <input id="newkey" className="input" style={{ width: 300, borderRadius: 999 }} type="password" autoComplete="off" placeholder="Paste your Gemini key" value={newKey} onChange={(e) => setNewKey(e.target.value)} />
          <button type="button" className="btn btn-next" onClick={saveKey}>Save key</button>
        </div>
      )}

      <div className="tabs" role="tablist" aria-label="Tailoring panels">
        {(["job", "resume", "check"] as Tab[]).map((t) => (
          <button key={t} role="tab" aria-selected={tab === t} onClick={() => setTab(t)}>{t[0].toUpperCase() + t.slice(1)}</button>
        ))}
      </div>

      <div className="work">
        <section className={`stack ${tab === "job" ? "on" : ""}`} data-pane="job" aria-label="Job">
          <div className="card" style={{ display: "grid", gap: 14 }}>
            <h1 className="job-title">Paste the job you&apos;re applying for</h1>
            <div className="field"><label htmlFor="company">Company</label><input id="company" className="input" value={company} onChange={(e) => setCompany(e.target.value)} /></div>
            <div className="field"><label htmlFor="jobtitle">Job title</label><input id="jobtitle" className="input" value={title} onChange={(e) => setTitle(e.target.value)} /></div>
            <div className="field"><label htmlFor="jd">Job description</label><textarea id="jd" className="textarea" value={jd} onChange={(e) => setJd(e.target.value)} placeholder="Paste the full job description" /></div>
            {error && !keyProblem && <p className="alert" role="alert">{error}</p>}
            <NextButton next={tailorIsNext} disabled={busy} onClick={tailor}>{result ? "Tailor again" : "Tailor my resume"}</NextButton>
          </div>
          <IntensityControl value={intensity} onChange={setIntensity} />
        </section>

        <section className={`card rcard ${tab === "resume" ? "on" : ""}`} data-pane="resume" aria-label="Tailored resume">
          <div className="rhead">
            <div className="rtitle">
              <h2>{result ? `Your resume for ${company}` : "Your tailored resume"}</h2>
              <span className="meta">{result ? `${result.pages} page${result.pages === 1 ? "" : "s"} · A4 · ATS-safe` : "Appears here after tailoring"}</span>
            </div>
            {result && draft && (<>
              <button type="button" className="btn" onClick={() => setDraft(null)} disabled={saving}>Cancel</button>
              <NextButton disabled={saving} onClick={saveEdits}>{saving ? "Checking…" : "Save changes"}</NextButton>
            </>)}
            {result && !draft && (<>
              <button type="button" className="btn" onClick={() => { setDraft(result.resume); setChanges(null); }}>Edit lines</button>
              <button type="button" className="btn" onClick={checkSpelling} disabled={saving}>{saving ? "Checking…" : "Check spelling"}</button>
              {blocked
                ? <NextButton next={false} disabled>Download PDF</NextButton>
                : <a className={`btn ${downloadIsNext ? "btn-next" : ""}`} href={api.pdfUrl(result.id)} download>Download PDF</a>}
            </>)}
          </div>
          {blocked && result && (
            <div className="flag" role="alert">
              <div>
                <strong>{result.violations.length} line{result.violations.length === 1 ? "" : "s"} need{result.violations.length === 1 ? "s" : ""} your attention before you can download</strong>
                <ul>{result.violations.map((v, i) => <li key={i}>{v.reason}<br /><span style={{ fontWeight: 400 }}>&ldquo;{v.line}&rdquo;</span></li>)}</ul>
              </div>
            </div>
          )}
          {changes && (
            <div className="changes" role="status">
              {changes.length === 0 ? "No spelling mistakes or typos found." : <>Fixed {changes.length} spelling issue{changes.length === 1 ? "" : "s"}:<ul>{changes.map((c, i) => <li key={i}>{c}</li>)}</ul></>}
            </div>
          )}
          {error && result && !keyProblem && <p className="alert" role="alert" style={{ borderRadius: 0 }}>{error}</p>}
          <div className="rbody">
            {busy ? (
              <div className="thinking" aria-live="polite">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src="/mascot/thinking.svg" alt="" />
                <strong>Tailoring your resume{company ? ` for ${company}` : ""}…</strong>
                <span className="hint">Reading the job, checking your fit, rewriting, then checking every line against your profile.</span>
              </div>
            ) : result && draft ? <ResumeEditor value={draft} onChange={setDraft} /> : result ? <ResumePreview r={result.resume} /> : (
              <div className="thinking">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src="/mascot/idle.svg" alt="" style={{ animation: "none" }} />
                <span className="hint">Paste a job and I&apos;ll show you how well you fit before you spend time on it.</span>
              </div>
            )}
          </div>
        </section>

        <aside className={`stack side ${tab === "check" ? "on" : ""}`} data-pane="check" aria-label="Fit and keywords">
          {result && <VerdictCard fit={result.fit} onTryAnother={tryAnother} />}
          {result && <AtsCard coverage={result.coverage} synonyms={result.synonyms} />}
        </aside>
      </div>
    </main>
  );
}
