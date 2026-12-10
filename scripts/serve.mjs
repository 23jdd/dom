import http from "node:http";
import { readFileSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { execFileSync } from "node:child_process";

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const goroot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8", windowsHide: true }).trim();
execFileSync("go", ["build", "-buildvcs=false", "-o", "examples/app.wasm", "./examples"], {
  cwd: root, env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, windowsHide: true, stdio: "inherit",
});
const files = {
  "/app.wasm": ["application/wasm", join(root, "examples/app.wasm")],
  "/wasm_exec.js": ["text/javascript", join(goroot, "lib/wasm/wasm_exec.js")],
};
const port = Number(process.env.PORT || 8080);
http.createServer((req, res) => {
  if (req.method !== "GET") { res.writeHead(405); res.end(); return; }
  const path = new URL(req.url, "http://localhost").pathname;
  const [type, file] = files[path] || ["text/html; charset=utf-8", join(root, "examples/index.html")];
  try { res.writeHead(200, { "Content-Type": type }); res.end(readFileSync(file)); }
  catch { res.writeHead(500); res.end("Failed to read build output"); }
}).listen(port, "127.0.0.1", () => console.log(`Open http://127.0.0.1:${port}`));
