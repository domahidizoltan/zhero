import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "./tests",
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: 1,
  reporter: [
    ["html", { outputFolder: "playwright-report", open: "never" }],
    ["list"],
  ],
  use: {
    baseURL: "http://localhost:17080",
    trace: "on-first-retry",
    screenshot: "only-on-failure",
    video: "retain-on-failure",
    headless: true,
    // Default timeout for actions
    actionTimeout: 5000,
    navigationTimeout: 5000,
  },
  // Run tests in alphabetical order by filename
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
  ],
  webServer: {
    command: "go run main.go",
    url: "http://localhost:17080/admin/page/list",
    reuseExistingServer: true,
    timeout: 10000,
    cwd: ".",
    env: {
      ZHERO_ADMIN_PORT: "17080",
      ZHERO_PUBLIC_PORT: "18080",
    },
  },
  // Global setup/teardown for database cleanup
  globalSetup: require.resolve("./tests/global-setup"),
  globalTeardown: require.resolve("./tests/global-teardown"),
});
