import type { Metadata } from "next";
import localFont from "next/font/local";
import "./globals.css";

// Self-hosted (variable font, all weights) so builds never depend on reaching Google Fonts.
const nunito = localFont({ src: "./fonts/nunito-sans-latin.woff2", variable: "--font-nunito", weight: "200 1000", display: "swap" });

export const metadata: Metadata = {
  title: "Jobbi",
  description: "Tailor your resume to each job. Truthfully.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={nunito.variable}>
      <body>{children}</body>
    </html>
  );
}
