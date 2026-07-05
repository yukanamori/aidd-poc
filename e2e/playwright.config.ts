import { defineConfig } from "@playwright/test";

// FE(vite preview :4173)と BE(:8080)は scripts/run-e2e.sh が起動する。
// フレーク抑制のため retries は 0(落ちたら直す。リトライで隠さない)。
export default defineConfig({
  testDir: "./tests",
  timeout: 30_000,
  retries: 0,
  workers: 1,
  reporter: [["list"]],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://127.0.0.1:4173",
    trace: "retain-on-failure",
  },
});
