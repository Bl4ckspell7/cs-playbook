import { paraglideVitePlugin } from "@inlang/paraglide-js";
import adapter from "@sveltejs/adapter-static";
import { sveltekit } from "@sveltejs/kit/vite";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

// The Go server (make dev-serve) answers /api, /auth (the sign-in callbacks) and /ws; Vite serves
// everything else in development.
const backend = "http://127.0.0.1:8080";

export default defineConfig({
  plugins: [
    tailwindcss(),
    paraglideVitePlugin({
      project: "./project.inlang",
      outdir: "./src/lib/paraglide",
      // Never the URL or a cookie: the choice stays in the browser, the browser's language comes next.
      strategy: ["localStorage", "preferredLanguage", "baseLocale"],
    }),
    sveltekit({
      compilerOptions: {
        // Runes everywhere except in libraries. Can go with Svelte 6.
        runes: ({ filename }) =>
          filename.split(/[/\\]/).includes("node_modules") ? undefined : true,
      },
      // A single-page app: Go serves 200.html for every path that isn't a file or the API.
      adapter: adapter({ fallback: "200.html" }),
    }),
  ],
  server: {
    proxy: {
      "/api": backend,
      "/auth": backend,
      "/ws": { target: backend, ws: true },
    },
  },
});
