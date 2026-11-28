"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { TopBar } from "@/components/TopBar";
import { api, ApiError } from "@/lib/api";

export default function AppLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const [ready, setReady] = useState(false);
  useEffect(() => {
    api.me().then(() => setReady(true)).catch((e) => {
      if (e instanceof ApiError && e.status === 401) router.replace("/login");
      else setReady(true);
    });
  }, [router]);
  if (!ready) return null;
  return (
    <>
      <TopBar />
      {children}
    </>
  );
}
