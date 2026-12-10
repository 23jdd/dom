// Runs real Go WASM tests in a headless Chromium browser; no npm dependencies.
import http from "node:http";
import { existsSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { execFileSync, spawn } from "node:child_process";

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const goroot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8", windowsHide: true }).trim();
const candidates = [process.env.BROWSER,
  "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
  "C:/Program Files/Microsoft/Edge/Application/msedge.exe",
  "C:/Program Files/Google/Chrome/Application/chrome.exe",
  join(process.env.LOCALAPPDATA || "", "Google/Chrome/Application/chrome.exe"),
  "/usr/bin/chromium", "/usr/bin/chromium-browser", "/usr/bin/google-chrome",
  "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
];
const browser = candidates.find(path => path && existsSync(path));
const manual = process.env.BROWSER_MODE === "manual";
if (!manual && !browser) throw new Error("Set BROWSER to a Chrome/Edge/Chromium executable path.");

const page = `<!doctype html><html><head><meta charset="utf-8"></head><body>
<script src="/wasm_exec.js"></script><script>
const lines = [], errors = [];
for (const name of ["log", "warn", "error"]) {
  const original = console[name].bind(console);
  console[name] = (...args) => { lines.push(args.join(" ")); if (name === "error") errors.push(args.join(" ")); original(...args); };
}
let sent = false;
async function finish(code) {
  if (sent) return; sent = true;
  await fetch("/result", { method: "POST", body: JSON.stringify({ code, lines, errors }) });
}
addEventListener("error", e => { console.error(e.message); finish(1); });
addEventListener("unhandledrejection", e => { console.error(String(e.reason)); finish(1); });
(async () => {
  const go = new Go();
  go.argv = ["dom.test", "-test.v", "-test.timeout=20s"];
  let code = 0; go.exit = value => { code = value; };
  const { instance } = await WebAssembly.instantiate(await (await fetch("/tests.wasm")).arrayBuffer(), go.importObject);
  await go.run(instance);
  await finish(code);
})().catch(e => { console.error(e.stack || String(e)); finish(1); });
</script></body></html>`;

async function runPackage(pkg) {
  const temporary = mkdtempSync(join(tmpdir(), "go-dom-browser-"));
  const wasmPath = join(temporary, "tests.wasm");
  let child, server, watchdog;
  try {
    execFileSync("go", ["test", "-c", "-buildvcs=false", "-o", wasmPath, pkg], {
      cwd: root, env: { ...process.env, GOOS: "js", GOARCH: "wasm" }, stdio: "inherit", windowsHide: true,
    });
    let resolveResult, rejectResult;
    const result = new Promise((resolve, reject) => { resolveResult = resolve; rejectResult = reject; });
    server = http.createServer((req, res) => {
      const path = new URL(req.url, "http://localhost").pathname;
      if (path === "/result" && req.method === "POST") {
        let body = "";
        req.setEncoding("utf8"); req.on("data", chunk => { body += chunk; });
        req.on("end", () => {
          try { const data = JSON.parse(body); res.end("ok"); resolveResult(data); }
          catch (error) { res.writeHead(400); res.end(); rejectResult(error); }
        });
        return;
      }
      let type = "text/html; charset=utf-8", body = page;
      if (path === "/wasm_exec.js") { type = "text/javascript"; body = readFileSync(join(goroot, "lib/wasm/wasm_exec.js")); }
      if (path === "/tests.wasm") { type = "application/wasm"; body = readFileSync(wasmPath); }
      if (path === "/test.style") { type = "text/css"; body = ".inline-test { color: rgb(40, 50, 60); }"; }
      res.writeHead(200, { "Content-Type": type }); res.end(body);
    });
    await new Promise(resolve => server.listen(0, "127.0.0.1", resolve));
    let diagnostic = "";
    const address = `http://127.0.0.1:${server.address().port}/`;
    if (manual) {
      console.log(`Open browser for ${pkg}: ${address}`);
    } else {
      child = spawn(browser, ["--headless=new", "--disable-gpu", "--no-sandbox", "--no-first-run", "--no-default-browser-check",
        ...JSON.parse(process.env.BROWSER_ARGS || "[]"),
        "--disable-background-networking", `--user-data-dir=${join(temporary, "profile")}`, address],
        { windowsHide: true, stdio: ["ignore", "ignore", "pipe"] });
      child.stderr.on("data", chunk => { diagnostic = (diagnostic + chunk).slice(-4000); });
      child.on("error", rejectResult);
      child.on("exit", code => rejectResult(new Error(`Browser exited early (${code}): ${diagnostic}`)));
    }
    watchdog = setTimeout(() => rejectResult(new Error(`Browser tests timed out: ${diagnostic}`)), manual ? 180000 : 30000);
    const data = await result;
    console.log(`\n${pkg}\n${data.lines.join("\n")}`);
    if (data.code !== 0 || data.errors.length) throw new Error(`${pkg}: test exit ${data.code}, browser errors: ${data.errors.join("; ")}`);
  } finally {
    clearTimeout(watchdog);
    if (child?.pid && child.exitCode === null) {
      if (process.platform === "win32") {
        try { execFileSync("taskkill", ["/PID", String(child.pid), "/T", "/F"], { windowsHide: true, stdio: "ignore" }); }
        catch { child.kill(); }
      } else { child.kill(); }
    }
    if (server) { server.closeAllConnections(); server.close(); }
    // Only remove the fresh, task-owned directory returned by mkdtempSync.
    try { rmSync(temporary, { recursive: true, force: true, maxRetries: 4, retryDelay: 100 }); }
    catch (error) { console.warn(`Temporary test directory retained: ${error.message}`); }
  }
}

for (const pkg of (process.argv.length > 2 ? process.argv.slice(2) : [".", "./style"])) {
  await runPackage(pkg);
}
