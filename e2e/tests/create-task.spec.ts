import { test, expect } from "@playwright/test";

// T-002: タスク作成
// Given 空のボード When タイトルを入れて追加 Then Todo列にカードが出て入力欄が空に戻る
test("T-002: タスクを作成するとTodo列に表示される", async ({ page }) => {
  await page.goto("/");
  const input = page.getByRole("textbox", { name: "タスクのタイトル" });
  await input.fill("牛乳を買う");
  await page.getByRole("button", { name: "追加" }).click();

  const todo = page.getByRole("region", { name: "Todo" });
  await expect(todo.getByText("牛乳を買う")).toBeVisible();
  await expect(input).toHaveValue("");
});
