import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // standalone embeds cacheComponents config in the server bundle, which a
  // Docker image needs because it does not copy next.config at runtime.
  output: "standalone",
  allowedDevOrigins: ["127.0.0.1"],
  experimental: {
    agentFeedback: true,
  },
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
