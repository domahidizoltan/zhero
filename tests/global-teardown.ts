import { FullConfig } from "@playwright/test";
import * as fs from "fs";
import * as path from "path";

async function globalTeardown(config: FullConfig) {
  // Optionally clean up after tests
  // We can leave the database for inspection if needed
  console.log("Test run completed");
}

export default globalTeardown;
