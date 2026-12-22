import { defineConfig } from "vite";

export default defineConfig({
  base: "/static/",
  build: {
    manifest: true,
    rollupOptions: {
      // The CMS resolves <site key>/<entry>.js and falls back to default.
      input: ["default/main.js", "default/editables.js", "default/email.scss"],
    },
  },
});
