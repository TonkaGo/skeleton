import { readFileSync, writeFileSync } from "node:fs";
import { execFileSync } from "node:child_process";

const read = (path) => readFileSync(new URL(path, import.meta.url), "utf8");
const manifest = JSON.parse(read("./dist/.vite/manifest.json"));
const css = read("./dist/" + manifest["default/email.scss"].file);
const template = read("../inky/dispatch.html");
const marker = "<!-- email-styles -->";
if (template.split(marker).length !== 2)
  throw new Error("Expected one email style marker");

const output = execFileSync(
  process.env.INKY_BIN || "inky",
  ["build", "--hybrid", "--bulletproof-buttons"],
  {
    input: template.replace(marker, () => "<style>" + css + "</style>"),
    encoding: "utf8",
  },
);
if (!output.includes("</html>")) throw new Error("Incomplete Inky output");
const mail = output;
writeFileSync(
  new URL("../templates/site/emails/dispatch.inky.html", import.meta.url),
  mail,
);
