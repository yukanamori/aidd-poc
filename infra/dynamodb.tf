# タスクテーブル。アクセスパターンが単純(全件Scan+ID指定CRUD)なためPKのみ。
# 注意(T-004レビュー): WIP制限の判定はアプリ層のカウント→更新で非アトミック。
# マルチユーザ運用にする場合は TransactWriteItems + 集約カウント項目による
# 条件付き書き込みへ移行すること(docs/deployment.md 参照)。
resource "aws_dynamodb_table" "tasks" {
  name         = "${var.app_name}-tasks"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "id"

  attribute {
    name = "id"
    type = "S"
  }

  point_in_time_recovery {
    enabled = true
  }
}
