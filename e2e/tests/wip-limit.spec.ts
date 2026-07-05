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

// 前のspecが残したDoing列のタスクを退避する(specはサーバ状態を共有するため)
async function drainDoing(page: Page) {
  const doingCards = page
    .getByRole("region", { name: "Doing" })
    .getByRole("listitem");
  for (let i = 0; i < 10 && (await doingCards.count()) > 0; i++) {
    const before = await doingCards.count();
    await doingCards.first().getByRole("button", { name: "←" }).click();
    await expect(doingCards).toHaveCount(before - 1);
  }
  await expect(doingCards).toHaveCount(0);
}

// T-004: Doing列のWIP制限(3件)
// Given Doingに3件 When 4件目を→ Then Todoに留まりエラーメッセージ表示
test("T-004: WIP制限超過はTodoに留まりエラーが表示される", async ({ page }) => {
  await page.goto("/");
  await drainDoing(page);
  const stamp = Date.now();
  const titles = [1, 2, 3, 4].map((i) => `WIP-${stamp}-${i}`);
  for (const t of titles) await addTask(page, t);

  for (const t of titles.slice(0, 3)) {
    await card(page, "Todo", t).getByRole("button", { name: "→" }).click();
    await expect(card(page, "Doing", t)).toBeVisible();
  }

  await card(page, "Todo", titles[3]).getByRole("button", { name: "→" }).click();
  await expect(page.getByRole("alert")).toBeVisible();
  await expect(card(page, "Todo", titles[3])).toBeVisible();
  await expect(card(page, "Doing", titles[3])).not.toBeVisible();
});
