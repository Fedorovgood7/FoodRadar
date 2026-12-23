import { test, expect } from "@playwright/test";
test("Next.js HMR подключается и форма входа доступна", async ({ page }) => {
  test.skip(!process.env.CHECK_HMR, "Только для next dev");
  let frames = 0;
  const errors: string[] = [];
  page.on("websocket", (socket) => {
    if (!socket.url().includes("/_next/")) return;
    socket.on("framereceived", () => frames++);
    socket.on("socketerror", (error) => errors.push(String(error)));
  });
  await page.goto("/", { waitUntil: "domcontentloaded" });
  await expect.poll(() => frames, { timeout: 15000 }).toBeGreaterThan(0);
  await expect(page.getByRole("button", { name: "Войти" })).toBeEnabled();
  expect(errors).toEqual([]);
});
