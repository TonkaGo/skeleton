import { execFileSync } from "node:child_process";
import { mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";

const read = (path) => readFileSync(new URL(path, import.meta.url), "utf8");
const manifest = JSON.parse(read("./dist/.vite/manifest.json"));
const css = (key) => read("./dist/" + manifest[key].file);
const shared = css("default/email.scss");
const marker = "<!-- email-styles -->";
const output = new URL("../templates/site/emails/", import.meta.url);

function compile(file) {
  if (!/^[a-zA-Z0-9_-]+\.html$/.test(file)) throw new Error("Invalid email filename: " + file);
  const source = read("../inky/" + file);
  if (source.split(marker).length !== 2)
    throw new Error(file + ": expected one " + marker);

  const name = file.slice(0, -5);
  const extra = "default/emails/" + name + ".scss";
  const styles = shared + "\n" + (manifest[extra] ? css(extra) : "");
  const args = ["build", "--hybrid"];
  // Dispatch uses a static Outlook button. Dynamic links must stay out of VML.
  if (name === "dispatch") args.push("--bulletproof-buttons");
  const html = execFileSync(process.env.INKY_BIN || "inky", args, {
    input: source.replace(marker, () => "<style>" + styles + "</style>"),
    encoding: "utf8",
  });
  if (!html.includes("</html>")) throw new Error(file + ": incomplete Inky output");
  return [name + ".inky.html", html];
}

const files = readdirSync(new URL("../inky/", import.meta.url))
  .filter((file) => file.endsWith(".html")).sort();
if (!files.length) throw new Error("No Inky templates found");
// Compile every source before replacing any checked-in template.
const emails = files.map(compile);
mkdirSync(output, { recursive: true });
for (const [name, html] of emails) writeFileSync(new URL(name, output), html);
