import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./tests",
  timeout: 60000,
  expect: { timeout: 12000 },
  workers: 1,
  reporter: "line",
  use: {
    baseURL: "http://127.0.0.1:5173",
    launchOptions: { executablePath: process.env.CHROME_PATH || undefined },
    screenshot: "only-on-failure",
  },
  webServer: {
    command: "node build",
    env: {
      AUTH_MODE: "local",
      APP_ORIGIN: "http://127.0.0.1:5173",
      ORIGIN: "http://127.0.0.1:5173",
      HOST: "127.0.0.1",
      PORT: "5173",
    },
    url: "http://127.0.0.1:5173/today",
    reuseExistingServer: true,
    timeout: 60000,
  },
});
