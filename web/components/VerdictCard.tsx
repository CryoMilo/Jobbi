import type { FitVerdict } from "@/lib/types";

const titles = { strong: "Strong match", good: "Good match", stretch: "Worth a stretch", long_shot: "Probably skip this one" };

export function VerdictCard({ fit, onTryAnother }: { fit: FitVerdict; onTryAnother: () => void }) {
  const longShot = fit.level === "long_shot";
  return (
    <div className="card">
      <div className="verdict">
        <div>
          <p className="vtitle">{titles[fit.level] ?? "Fit checked"}</p>
          <p className="vsub">You meet {fit.requiredMet} of {fit.requiredTotal} required</p>
        </div>
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src={longShot ? "/mascot/worried.svg" : "/mascot/happy.svg"} alt="" />
      </div>
      {longShot && <button type="button" className="btn btn-next" style={{ marginTop: 16, width: "100%" }} onClick={onTryAnother}>Try a different job</button>}
      {fit.reason && <p className="weak"><b>{longShot ? "Why: " : "Weakest spot: "}</b>{fit.reason}</p>}
    </div>
  );
}
