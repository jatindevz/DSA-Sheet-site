import { sveltekit } from "@sveltejs/kit/vite";
import node from "@sveltejs/adapter-node";
import vercel from "@sveltejs/adapter-vercel";
import { defineConfig } from "vite";

export default defineConfig({
  // Vercel disables require(ESM). Bundle the CommonJS sanitizer with its
  // ESM-only parser so the detail route can load in the server function.
  ssr: { noExternal: ["sanitize-html", "htmlparser2"] },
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
