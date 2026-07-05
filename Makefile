# 品質ゲート(CI/ローカルの単一の真実)
.PHONY: verify verify-integration tools

verify:
	bash scripts/verify.sh

# ローカル専用(T-010): LocalStack統合テスト+terraform plan。CIには含めない
verify-integration:
	bash scripts/verify-integration.sh

tools:
	bash scripts/install-tools.sh
