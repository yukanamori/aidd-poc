import { test, expect, type Page } from "@playwright/test";

async function addTask(page: Page, title: string) {
  await page.getByRole("textbox", { name: "タスクのタイトル" }).fill(title);
  await page.getByRole("button", { name: "追加" }).click();
  await expect(
    page.getByRole("region", { name: "Todo" }).getByText(title),
  ).toBeVisible();
}

// T-005: タスク削除
// Given 列にタスクがある When 「×」を押す Then カードがボードから消える
test("T-005: ×でカードがボードから消える", async ({ page }) => {
  await page.goto("/");
  const title = `削除テスト-${Date.now()}`;
  await addTask(page, title);

  await page
    .getByRole("region", { name: "Todo" })
    .getByRole("listitem")
    .filter({ hasText: title })
    .getByRole("button", { name: "×" })
    .click();

  await expect(page.getByText(title)).not.toBeVisible();
});
