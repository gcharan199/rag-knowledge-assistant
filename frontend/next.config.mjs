import { fileURLToPath } from "node:url";
import { dirname } from "node:path";

const __dirname = dirname(fileURLToPath(import.meta.url));

/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  // Pin the file-tracing root to this app so Next does not walk up and pick a
  // stray lockfile in a parent directory as the workspace root.
  outputFileTracingRoot: __dirname,
  // The API base URL is read at build/runtime from the environment so the same
  // image works against local and deployed backends.
  env: {
    NEXT_PUBLIC_API_BASE_URL:
      process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080",
  },
};

export default nextConfig;
