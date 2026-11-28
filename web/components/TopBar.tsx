"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { KeyChip } from "./KeyChip";

const links = [
  { href: "/profile", label: "Profile" },
  { href: "/tailor", label: "Tailor" },
  { href: "/history", label: "History" },
];

export function TopBar() {
  const path = usePathname();
  return (
    <header className="topbar">
      <Link className="brand" href="/tailor">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src="/mascot/idle.svg" alt="" />Jobbi
      </Link>
      <nav className="nav" aria-label="Main">
        {links.map((l) => (
          <Link key={l.href} href={l.href} aria-current={path.startsWith(l.href) || (l.href === "/profile" && path.startsWith("/checkup")) ? "page" : undefined}>{l.label}</Link>
        ))}
      </nav>
      <KeyChip />
    </header>
  );
}
