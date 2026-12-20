// E2E smoke suite: drives the real webapp against the real API in headless
// Chromium. Self-contained and self-cleaning:
//   - starts the API (go run ./cmd) on a test port with a temp SQLite DB
//   - starts the webapp dev server on a test port pointing at that API
//   - runs the checks below in a fresh browser context
//   - on exit (pass or fail) stops both servers and deletes the temp DB
//
// Run from webapp/: pnpm test:e2e
// Requires the Chromium browser once: npx playwright install chromium
import { spawn } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";

const webappDir = dirname(dirname(fileURLToPath(import.meta.url)));
const repoDir = dirname(webappDir);
const API_PORT = process.env.E2E_API_PORT ?? "18080";
const WEB_PORT = process.env.E2E_WEB_PORT ?? "15173";
const API_URL = `http://localhost:${API_PORT}`;
const WEB_URL = `http://localhost:${WEB_PORT}`;

// --- startup ---------------------------------------------------------------

const tempDir = mkdtempSync(join(tmpdir(), "pft-e2e-"));
const children = [];

function start(cmd, args, options) {
  // detached: true puts the child in its own process group so cleanup can
  // kill the whole tree (go run spawns a compiled binary; pnpm spawns vite)
  const child = spawn(cmd, args, { detached: true, stdio: ["ignore", "pipe", "pipe"], ...options });
  children.push(child);
  child.stdout.on("data", () => {});
  child.stderr.on("data", (d) => process.stderr.write(`[${cmd}] ${d}`));
  return child;
}

async function waitFor(url, name, timeoutMs = 90000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const res = await fetch(url);
      if (res.status < 500) return;
    } catch {
      // not up yet
    }
    await new Promise((r) => setTimeout(r, 500));
  }
  throw new Error(`timed out waiting for ${name} at ${url}`);
}

function cleanup() {
  for (const child of children) {
    try {
      process.kill(-child.pid, "SIGTERM");
    } catch {
      // already gone
    }
  }
  rmSync(tempDir, { recursive: true, force: true });
}

process.on("exit", cleanup);
process.on("SIGINT", () => {
  cleanup();
  process.exit(130);
});

start("go", ["run", "./cmd"], {
  cwd: join(repoDir, "api"),
  env: { ...process.env, DB_PATH: join(tempDir, "e2e.db"), JWT_SECRET: "e2e-secret", PORT: API_PORT },
});
start("pnpm", ["dev", "--port", WEB_PORT, "--strictPort"], {
  cwd: webappDir,
  env: { ...process.env, VITE_API_URL: API_URL },
});

await waitFor(`${API_URL}/auth/login`, "API");
await waitFor(WEB_URL, "webapp");

// --- checks ----------------------------------------------------------------

let failures = 0;
function check(name, cond) {
  console.log(`${cond ? "PASS" : "FAIL"}  ${name}`);
  if (!cond) failures++;
}

const browser = await chromium.launch();
try {
  // --- user A: full flow ---
  const ctxA = await browser.newContext();
  const pageA = await ctxA.newPage();

  await pageA.goto(`${WEB_URL}/`);
  await pageA.waitForURL("**/login");
  check("unauthenticated / redirects to /login", pageA.url().endsWith("/login"));

  await pageA.getByRole("link", { name: /need an account/i }).click();
  await pageA.waitForURL("**/register");
  await pageA.getByLabel("Email").fill("e2e-a@example.com");
  await pageA.getByLabel("Password").fill("password123");
  await pageA.getByRole("button", { name: "Register" }).click();
  await pageA.waitForURL("**/login");
  check("register redirects to /login", pageA.url().endsWith("/login"));

  await pageA.getByLabel("Email").fill("e2e-a@example.com");
  await pageA.getByLabel("Password").fill("password123");
  await pageA.getByRole("button", { name: "Log in" }).click();
  await pageA.getByRole("heading", { name: "Accounts" }).waitFor();
  check("login lands on the accounts page", true);
  await pageA.getByText("No accounts yet").waitFor();
  check("new user sees the empty state", true);

  const tokenA = await pageA.evaluate(() => localStorage.getItem("token"));
  check("JWT stored in localStorage after login", !!tokenA);

  await pageA.getByRole("link", { name: "New account" }).click();
  await pageA.waitForURL("**/accounts/new");
  await pageA.getByLabel("Name").fill("E2E Bank");
  await pageA.getByLabel("Type").selectOption("Bank");
  await pageA.getByLabel("Currency").selectOption("EUR");
  await pageA.getByRole("button", { name: "Add account" }).click();
  await pageA.waitForURL(`${WEB_URL}/`);
  await pageA.getByRole("link", { name: "E2E Bank" }).waitFor();
  check("account created and listed", true);

  await pageA.getByRole("link", { name: "E2E Bank" }).click();
  await pageA.waitForURL(/\/accounts\/\d+$/);
  await pageA.getByRole("link", { name: "Add movement" }).click();
  await pageA.waitForURL("**/movements/new");
  await pageA.getByLabel("Description").fill("E2E Salary");
  await pageA.getByLabel("Amount").fill("1000.00");
  await pageA.getByLabel("Movement type").selectOption("Credit");
  await pageA.getByRole("button", { name: "Add movement" }).click();
  await pageA.waitForURL(/\/accounts\/\d+$/);
  await pageA.getByText("E2E Salary").waitFor();
  check("movement created and visible on the account page", true);

  const bodyText = await pageA.textContent("body");
  check("balance reflects the movement (1000.00)", bodyText.includes("1000.00"));

  await pageA.getByRole("link", { name: "Log out" }).click();
  await pageA.waitForURL("**/login");
  const tokenAfterLogout = await pageA.evaluate(() => localStorage.getItem("token"));
  check("logout clears the token and returns to /login", tokenAfterLogout === null);

  await pageA.goto(`${WEB_URL}/`);
  await pageA.waitForURL("**/login");
  check("protected route redirects to /login after logout", true);

  await pageA.getByLabel("Email").fill("e2e-a@example.com");
  await pageA.getByLabel("Password").fill("password123");
  await pageA.getByRole("button", { name: "Log in" }).click();
  await pageA.getByRole("link", { name: "E2E Bank" }).waitFor();
  check("data persists across sessions", true);

  // --- user B: isolation ---
  const ctxB = await browser.newContext();
  const pageB = await ctxB.newPage();
  await pageB.goto(`${WEB_URL}/register`);
  await pageB.getByLabel("Email").fill("e2e-b@example.com");
  await pageB.getByLabel("Password").fill("password123");
  await pageB.getByRole("button", { name: "Register" }).click();
  await pageB.waitForURL("**/login");
  await pageB.getByLabel("Email").fill("e2e-b@example.com");
  await pageB.getByLabel("Password").fill("password123");
  await pageB.getByRole("button", { name: "Log in" }).click();
  await pageB.getByText("No accounts yet").waitFor();
  check("second user sees no data (UI isolation)", true);

  const tokenB = await pageB.evaluate(() => localStorage.getItem("token"));
  const res = await pageB.request.get(`${API_URL}/accounts/1`, {
    headers: { Authorization: `Bearer ${tokenB}` },
  });
  check("second user gets 404 on the first user's account (API isolation)", res.status() === 404);

  const resNoToken = await pageB.request.get(`${API_URL}/accounts`);
  check("API rejects requests without a token (401)", resNoToken.status() === 401);
} finally {
  await browser.close();
}

console.log(failures === 0 ? "\nE2E ALL PASS" : `\nE2E FAILED (${failures} failures)`);
process.exit(failures === 0 ? 0 : 1);
