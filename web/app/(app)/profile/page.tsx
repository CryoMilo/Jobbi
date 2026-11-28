"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { aiKey } from "@/lib/aiKey";

// Stopgap until the check-up wizard (plan 2): paste the master profile and honesty rules as JSON.
export default function ProfilePage() {
  const [profileText, setProfileText] = useState("");
  const [rulesText, setRulesText] = useState("");
  const [version, setVersion] = useState<number | null>(null);
  const [error, setError] = useState("");
  const [saved, setSaved] = useState("");
  const [busy, setBusy] = useState(false);
  const [key, setKey] = useState("");
  const [keySaved, setKeySaved] = useState(false);

  useEffect(() => {
    api.getProfile()
      .then((r) => { setProfileText(JSON.stringify(r.profile, null, 2)); setVersion(r.version); })
      .catch(() => setProfileText(""));
    // No saved rules comes back as all-empty fields; show an empty box, not a template that looks filled in.
    api.getRules().then((r) => {
      const empty = !r.bannedPhrases?.length && !Object.keys(r.skillConfidence ?? {}).length && !r.contextFacts?.length && !r.synonyms?.length && !r.pageLimit;
      setRulesText(empty ? "" : JSON.stringify(r, null, 2));
    }).catch(() => setRulesText(""));
    setKeySaved(!!aiKey.get());
  }, []);

  async function save() {
    setError("");
    setSaved("");
    let profile, rules;
    try {
      profile = JSON.parse(profileText);
      rules = rulesText.trim() ? JSON.parse(rulesText) : null;
    } catch {
      setError("That isn't valid JSON.");
      return;
    }
    setBusy(true);
    try {
      const r = await api.putProfile(profile);
      if (rules) await api.putRules(rules);
      setVersion(r.version);
      setSaved(`Saved as version ${r.version}.`);
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Couldn't save. Is Jobbi running?");
    } finally {
      setBusy(false);
    }
  }

  function saveKey() {
    if (!key.trim()) return;
    aiKey.set(key);
    setKey("");
    setKeySaved(true);
    window.dispatchEvent(new Event("jobbi:key"));
  }

  return (
    <main className="page" style={{ maxWidth: 1040, display: "grid", gap: 24 }}>
      <section className="card" style={{ display: "flex", gap: 16, alignItems: "center", flexWrap: "wrap" }}>
        <div style={{ flex: "1 1 320px" }}>
          <h2>Resume check-up</h2>
          <p className="hint">Upload your resume and answer a few questions. Jobbi builds your profile and honesty rules for you, no JSON needed.</p>
        </div>
        <Link className={`btn ${version ? "" : "btn-next"}`} href="/checkup">{version ? "Run it again" : "Start the check-up"}</Link>
      </section>
      <section className="card" id="key" style={{ display: "grid", gap: 14 }}>
        <h2>Your Gemini key</h2>
        <p className="hint">Jobbi uses your own Google Gemini key. It stays in this browser and is sent only when you tailor a resume. Get a free key at aistudio.google.com/apikey.</p>
        <div style={{ display: "flex", gap: 10, flexWrap: "wrap" }}>
          <label className="sr" htmlFor="gemini-key">Gemini API key</label>
          <input id="gemini-key" className="input" style={{ flex: "1 1 280px" }} type="password" autoComplete="off"
            placeholder={keySaved ? "Key saved. Paste a new one to replace it" : "Paste your Gemini key"} value={key} onChange={(e) => setKey(e.target.value)} />
          <button type="button" className={`btn ${keySaved ? "" : "btn-next"}`} onClick={saveKey}>Save key</button>
        </div>
      </section>

      <section className="card" style={{ display: "grid", gap: 18 }}>
        <div>
          <h2>Your master profile</h2>
          <p className="hint">{version ? `Version ${version}. ` : ""}Everything Jobbi writes comes from here, so keep it true.</p>
        </div>
        <div className="field">
          <label htmlFor="profile-json">Profile JSON</label>
          <textarea id="profile-json" className="textarea" spellCheck={false} style={{ fontFamily: "ui-monospace, monospace", fontSize: 13 }}
            value={profileText} onChange={(e) => setProfileText(e.target.value)} />
        </div>
        <div className="field">
          <label htmlFor="rules-json">Honesty rules JSON</label>
          <textarea id="rules-json" className="textarea" spellCheck={false} style={{ fontFamily: "ui-monospace, monospace", fontSize: 13, minHeight: 140 }}
            placeholder={'{"bannedPhrases": ["full-stack"], "skillConfidence": {"Node.js": "familiar"}, "pageLimit": 1}'}
            value={rulesText} onChange={(e) => setRulesText(e.target.value)} />
        </div>
        {error && <p className="alert" role="alert">{error}</p>}
        {saved && <p className="notice" role="status">{saved}</p>}
        <div><button type="button" className={`btn ${keySaved ? "btn-next" : ""}`} disabled={busy} onClick={save}>Save profile</button></div>
      </section>
    </main>
  );
}
