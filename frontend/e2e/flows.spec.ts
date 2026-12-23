import { test, expect } from "@playwright/test";
import { randomUUID } from "node:crypto";
test("регистрация, кладовая, рецепт, дневник и покупки", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => console.log(error.message));
  page.setDefaultTimeout(10000);
  page.on("pageerror", (e) => errors.push(e.message));
  const click = async (name: string) =>
    page.getByRole("button", { name, exact: true }).first().click();
  async function layout() {
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollWidth - innerWidth),
      )
      .toBeLessThanOrEqual(1);
  }
  const result = await page.goto("/", { waitUntil: "domcontentloaded" });
  expect(result?.headers()["x-frame-options"]).toBe("DENY");
  await layout();
  await click("Войти");
  await click("Регистрация");
  await page.locator("[name=email]").fill(randomUUID() + "@example.org");
  await page.locator("[name=password]").fill(randomUUID());
  await page.locator("[name=name]").fill("Проверка интерфейса");
  await click("Создать аккаунт");
  await expect(page.getByRole("heading", { name: "Кладовая" })).toBeVisible();
  try {
    await layout();
    await click("＋ Добавить");
    await page.locator("[name=quantity]").fill("300");
    await click("Сохранить");
    await expect(page.getByText(/300 мл/).first()).toBeVisible();
    await click("Рецепты");
    await expect(page.locator(".dishCard").first()).toBeVisible();
    await layout();
    await page.locator(".dishCard").first().click();
    await layout();
    await click("В дневник");
    await page.locator("[name=quantity]").fill("1.5");
    await click("Сохранить");
    await expect(page.getByText(/1.5 порц/)).toBeVisible();
    await layout();
    await click("История");
    await expect(page.getByText(/Дни с записями · 1/)).toBeVisible();
    await layout();
    await click("Покупки");
    await page.getByPlaceholder("Новый список").fill("Дом");
    await click("Добавить");
    await page.getByPlaceholder("Продукт", { exact: true }).fill("Молоко");
    await page
      .getByRole("button", { name: "Добавить", exact: true })
      .last()
      .click();
    await expect(page.getByRole("checkbox").first()).toBeVisible();
    await layout();
    await click("Рекомендации");
    await expect(page.getByText("Что докупить")).toBeVisible();
    await layout();
    expect(errors).toEqual([]);
  } finally {
    const response = await page.request.delete("/api/v1/me", {
      headers: { "X-FoodRadar": "1" },
    });
    expect(response.status()).toBe(204);
  }
});
