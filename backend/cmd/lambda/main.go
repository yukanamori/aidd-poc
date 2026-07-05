// AWS Lambda エントリポイント(API Gatewayプロキシ統合、payload format v2)。
// 実AWSへの接続はT-007のスコープ外(単体テスト不要、go buildが通ることのみが受入基準)。
package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"kanban/internal/adapter/dynamodb"
	"kanban/internal/adapter/httpapi"
	"kanban/internal/app"
)

func main() {
	table := os.Getenv("TASKS_TABLE")
	if table == "" {
		log.Fatal("環境変数 TASKS_TABLE が設定されていません")
	}

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("AWS設定の読み込みに失敗しました: %v", err)
	}

	client := awsdynamodb.NewFromConfig(cfg)
	repo := dynamodb.NewTaskRepository(client, table)
	svc := app.NewTaskService(repo)
	handler := httpapi.NewHandler(svc)
	adapter := httpadapter.NewV2(handler)

	lambda.Start(func(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		return adapter.ProxyWithContext(ctx, event)
	})
}
