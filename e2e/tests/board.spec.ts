import { test, expect } from "@playwright/test";

// T-001: プロジェクトスキャフォールド
// 受入基準: ルートページに見出し「Kanban」と3列(Todo/Doing/Done)が表示される
test("T-001: ボードに3つの列が表示される", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Kanban" })).toBeVisible();
  for (const col of ["Todo", "Doing", "Done"]) {
    await expect(
      page.getByRole("region", { name: col }).getByRole("heading", { name: col }),
    ).toBeVisible();
  }
});

// T-001: ヘルスチェック(FE経由のAPIプロキシが機能していることも兼ねて検証)
test("T-001: /api/healthz が ok を返す", async ({ request }) => {
  const res = await request.get("/api/healthz");
  expect(res.status()).toBe(200);
  expect(await res.json()).toEqual({ status: "ok" });
});
