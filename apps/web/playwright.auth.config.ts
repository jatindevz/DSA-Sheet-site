import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "./auth-tests",
  timeout: 90000,
  workers: 1,
  expect: { timeout: 12000 },
  reporter: "line",
  use: {
    baseURL: "http://127.0.0.1:5175",
    launchOptions: { executablePath: process.env.CHROME_PATH || undefined },
    screenshot: "only-on-failure",
  },
  webServer: {
    command: "node ../../ops/supabase.mjs test start",
    url: "http://127.0.0.1:5175/sign-in",
    reuseExistingServer: false,
    timeout: 45000,
  },
});
