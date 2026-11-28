"use client";

import { useEffect, useState } from "react";
import { aiKey } from "@/lib/aiKey";

export function KeyChip({ bad = false }: { bad?: boolean }) {
  const [hasKey, setHasKey] = useState<boolean | null>(null);
  useEffect(() => {
    const update = () => setHasKey(!!aiKey.get());
    update();
    window.addEventListener("jobbi:key", update);
    return () => window.removeEventListener("jobbi:key", update);
  }, []);
  if (hasKey === null) return <div className="keychip" aria-hidden />;
  const ok = hasKey && !bad;
  return (
    <a href="/profile#key" className={`keychip ${ok ? "" : "bad"}`} style={{ textDecoration: "none" }}>
      <span className="dot" />
      <span>{bad ? "Gemini key rejected" : hasKey ? "Gemini key saved in this browser" : "Add your Gemini key"}</span>
    </a>
  );
}
