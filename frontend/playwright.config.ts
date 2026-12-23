import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "./e2e",
  workers: 1,
  timeout: 60000,
  use: {
    baseURL: process.env.WEB_URL || "http://127.0.0.1:3000",
    channel: process.env.PW_CHANNEL || undefined,
    locale: "ru-RU",
  },
  projects: [320, 390, 768, 1280].map((width) => ({
    name: String(width),
    use: { viewport: { width, height: 840 } },
  })),
});
