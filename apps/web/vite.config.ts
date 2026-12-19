import { sveltekit } from "@sveltejs/kit/vite";
import node from "@sveltejs/adapter-node";
import vercel from "@sveltejs/adapter-vercel";
import { defineConfig } from "vite";

export default defineConfig({
  // The function cannot require the ESM parser, and Vercel's file tracer
  // misses the remaining CommonJS requires after Vite rewrites them.
  // Bundle the sanitizer's require() chain in the server-only route.
  ssr: {
    noExternal: [
      "sanitize-html",
      "htmlparser2",
      "escape-string-regexp",
      "is-plain-object",
      "launder",
      "dayjs",
      "postcss",
      "nanoid",
      "picocolors",
      "source-map-js",
    ],
  },
  plugins: [
    sveltekit({
      adapter:
        process.env.VERCEL === "1" || process.env.REVISIT_BUILD === "vercel"
          ? vercel({ runtime: "nodejs24.x" })
          : node(),
      csp: {
        directives: {
          "base-uri": ["none"],
          "frame-ancestors": ["none"],
          "object-src": ["none"],
          "script-src": ["self"],
        },
      },
    }),
  ],
});
