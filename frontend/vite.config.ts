import { defineConfig } from "vite";

// One build for every layout: each folder under layouts/ is a layout of
// a site (the folder name must match the site key, or "default" for the
// standard site). The core serves dist/ under /static/ and the manifest
// maps entries to their hashed files ({{ .Doc.LayoutStyles "main" }}).
export default defineConfig({
  base: "/static/",
  build: {
    manifest: true,
    outDir: "dist",
    emptyOutDir: true,
    rollupOptions: {
      input: ["demo-layout/main.js"],
    },
  },
});
