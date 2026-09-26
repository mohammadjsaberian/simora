import type {NextConfig} from "next";
import createNextIntlPlugin from "next-intl/plugin";

const panelApi = process.env.PANEL_API_URL ?? "http://127.0.0.1:8000";

const nextConfig: NextConfig = {
  async rewrites() {
    return [
      {
        source: "/api/backend/:path*",
        destination: `${panelApi}/api/:path*`
      }
    ];
  },
  async headers() {
    return [
      {
        source: "/sw.js",
        headers: [
          {key: "Content-Type", value: "application/javascript; charset=utf-8"},
          {key: "Cache-Control", value: "no-cache, no-store, must-revalidate"}
        ]
      }
    ];
  }
};

export default createNextIntlPlugin("./src/i18n/request.ts")(nextConfig);
