import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  // Tailoring makes several AI calls and renders a PDF; the 30s default proxy timeout is too short.
  experimental: { proxyTimeout: 300_000 },
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${process.env.API_URL ?? "http://localhost:8080"}/api/:path*` }];
  },
};

export default nextConfig;
