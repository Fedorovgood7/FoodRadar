import { expect, type Page } from "@playwright/test";
export async function openMail(page: Page, email: string, purpose: string) {
  const inbox = "http://127.0.0.1:8025/api/v1/";
  let hash = "";
  await expect
    .poll(
      async () => {
        const { messages } = await (
          await page.request.get(inbox + "messages?limit=100")
        ).json();
        for (const m of messages) {
          if (!m.To.some((t: { Address: string }) => t.Address === email))
            continue;
          const { Text } = await (
            await page.request.get(inbox + "message/" + m.ID)
          ).json();
          const link = Text.match(new RegExp("#" + purpose + "=[A-Z2-7]+"));
          if (link) {
            hash = link[0];
            return true;
          }
        }
        return false;
      },
      { timeout: 10000 },
    )
    .toBeTruthy();
  await page.goto("/" + hash);
}
