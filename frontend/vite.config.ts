import { readdirSync } from "node:fs";
import { defineConfig } from "vite";

const mailStyles = readdirSync("default/emails")
  .filter((file) => file.endsWith(".scss") && !file.startsWith("_"))
  .map((file) => "default/emails/" + file);

export default defineConfig({
  base: "/static/",
  build: {
    manifest: true,
    rollupOptions: {
      // The CMS resolves <site key>/<entry>.js and falls back to default.
      input: ["default/main.js", "default/editables.js", "default/email.scss", ...mailStyles],
    },
  },
});
