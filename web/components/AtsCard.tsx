import type { Coverage, Synonym } from "@/lib/types";

export function AtsCard({ coverage, synonyms }: { coverage: Coverage; synonyms: Synonym[] | null }) {
  return (
    <div className="card">
      <h2 className="num">The ATS will find {coverage.matched.length} of {coverage.total} keywords</h2>
      <p className="hint" style={{ marginTop: 4 }}>Checked on the PDF text, exactly as an ATS reads it.</p>
      {coverage.missing.length > 0 && (<>
        <p className="kw-h">Missing, not in your profile</p>
        <div className="chips">{coverage.missing.map((k) => <span key={k} className="chip miss">{k}</span>)}</div>
      </>)}
      {coverage.matched.length > 0 && (<>
        <p className="kw-h">Matched</p>
        <div className="chips">{coverage.matched.map((k) => <span key={k} className="chip">{k}</span>)}</div>
      </>)}
      {synonyms && synonyms.length > 0 && (
        <div className="treated">
          Wording matched to the job:
          {synonyms.map((s) => <span key={s.jobTerm}>Treated &quot;{s.profileSkill}&quot; as &quot;{s.jobTerm}&quot;</span>)}
        </div>
      )}
    </div>
  );
}
