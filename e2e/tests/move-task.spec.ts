import { test, expect, type Page } from "@playwright/test";

async function addTask(page: Page, title: string) {
  await page.getByRole("textbox", { name: "タスクのタイトル" }).fill(title);
  await page.getByRole("button", { name: "追加" }).click();
  await expect(
    page.getByRole("region", { name: "Todo" }).getByText(title),
  ).toBeVisible();
}

function card(page: Page, column: string, title: string) {
  return page
    .getByRole("region", { name: column })
    .getByRole("listitem")
    .filter({ hasText: title });
}

// T-003: 状態遷移(隣接列間のみ)
test("T-003: →でDoingへ、→→←でDoneからDoingへ戻る", async ({ page }) => {
  await page.goto("/");
  const title = `移動テスト-${Date.now()}`;
  await addTask(page, title);

  // Todo → Doing
  await card(page, "Todo", title).getByRole("button", { name: "→" }).click();
  await expect(card(page, "Doing", title)).toBeVisible();

  // Doing → Done → Doing
  await card(page, "Doing", title).getByRole("button", { name: "→" }).click();
  await expect(card(page, "Done", title)).toBeVisible();
  await card(page, "Done", title).getByRole("button", { name: "←" }).click();
  await expect(card(page, "Doing", title)).toBeVisible();
});
