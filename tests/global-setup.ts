import { FullConfig } from "@playwright/test";
import * as fs from "fs";
import * as path from "path";

async function globalSetup(config: FullConfig) {
  // Remove any uploaded files (safe to do while server is running)
  const projectRoot = path.resolve(__dirname, "..");
  const uploadsDir = path.join(projectRoot, "zhero-content", "uploads");
  if (fs.existsSync(uploadsDir)) {
    console.log(`Removing uploads directory: ${uploadsDir}`);
    fs.rmSync(uploadsDir, { recursive: true, force: true });
    console.log("Uploads directory removed");
  }

  // Uncomment to clean up database before tests:
  // const dbPath = path.join(projectRoot, "zhero.db");
  // if (fs.existsSync(dbPath)) {
  //   fs.unlinkSync(dbPath);
  // }

  // Note: We don't delete the database here because the webServer may already
  // be running with it open. Instead, we set reuseExistingServer: false in
  // playwright.config.ts so a fresh server (and fresh database) starts each test run.
  console.log(
    "Global setup complete - database will be recreated by fresh server instance",
  );
}

export default globalSetup;
