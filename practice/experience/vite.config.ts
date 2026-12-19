import { sveltekit } from "@sveltejs/kit/vite";
import node from "@sveltejs/adapter-node";
import vercel from "@sveltejs/adapter-vercel";
import { defineConfig } from "vite";

export default defineConfig({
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
