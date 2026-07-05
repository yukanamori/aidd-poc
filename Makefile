# 品質ゲート(CI/ローカルの単一の真実)
.PHONY: verify tools

verify:
	bash scripts/verify.sh

tools:
	bash scripts/install-tools.sh
