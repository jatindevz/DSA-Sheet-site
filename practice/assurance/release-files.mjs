// Check filenames and configured private values without printing credentials.
import { execFileSync } from "node:child_process";
import { readFileSync, existsSync } from "node:fs";
import { parseEnv } from "node:util";
import { fileURLToPath } from "node:url";

process.chdir(fileURLToPath(new URL("../../", import.meta.url)));
const git = (...args) => execFileSync("git", args, { maxBuffer: 32 * 1024 * 1024 });
const staged = git("ls-files", "-z").toString().split("\0").filter(Boolean);
const deny = /(^|\/)(?:\.env(?:\..*)?|\.local|codejeet|\.vercel|node_modules|vercel-production\.env|.*\.(?:pem|key|p12))(?:\/|$)/;
const unsafe = new Set(staged.filter((f) => deny.test(f)));
const privateValues = [".env", "practice/.local/vercel-production.env"]
  .filter((f) => existsSync(f))
  .flatMap((f) => Object.entries(parseEnv(readFileSync(f, "utf8"))))
  .filter(([name, v]) => !name.startsWith("NEXT_PUBLIC_") &&
    /(SECRET|SERVICE_ROLE|DATABASE_URL|DB_URL|RESEND_API_KEY|PASSWORD)/.test(name) && v.length >= 10)
  .map(([, v]) => v);
const sources = git("ls-files", "-z", "--cached", "--others", "--exclude-standard",
  "--", "practice", "docs", "vercel.json", ".vercelignore", ".github").toString().split("\0").filter(Boolean);
const risky = /sb_secret_[A-Za-z0-9_-]{20,}|eyJ[\w-]{16,}\.eyJ[\w-]{30,}\.[\w-]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY-----/;
function inspect(path, bytes) {
  if (deny.test(path) || privateValues.some((v) => bytes.includes(v)) || risky.test(bytes.toString()))
    unsafe.add(path);
}
for (const file of sources) if (existsSync(file)) inspect(file, readFileSync(file));
// Check staged contents independently of later working-tree changes.
for (const file of git("diff", "--cached", "--name-only", "--diff-filter=ACMR", "-z").toString().split("\0").filter(Boolean))
  inspect(file, git("show", ":" + file));
if (unsafe.size) {
  console.error("Do not release. Review these paths:", [...unsafe]);
  process.exit(1);
}
console.log("No excluded paths or matching private credentials in the release files or staged changes.");
