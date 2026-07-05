//go:build integration

// T-010: LocalStackの実DynamoDB APIを相手に、dynamodbアダプタが
// fake検証(T-007, repo_test.go)と同じ契約を満たすことを確認する統合テスト。
// 単体テストとはビルドタグ integration で分離し、make verify-integration からのみ実行する
// (CIの make verify には含めない。実AWSは呼ばない)。
package dynamodb_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dynamo "kanban/internal/adapter/dynamodb"
	"kanban/internal/domain"
	"kanban/internal/port"
)

// newLocalStackClient は DYNAMODB_ENDPOINT(LocalStack)へ向けた実SDKクライアントを作る。
// 環境変数未設定なら明示的にスキップする(このテストは verify-integration 専用)。
func newLocalStackClient(t *testing.T) *awsdynamodb.Client {
	t.Helper()
	endpoint := os.Getenv("DYNAMODB_ENDPOINT")
	if endpoint == "" {
		t.Skip("DYNAMODB_ENDPOINT 未設定のためスキップ(make verify-integration から実行すること)")
	}
	return awsdynamodb.New(awsdynamodb.Options{
		Region:       "ap-northeast-1",
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
	})
}

// newIntegrationRepo はテストごとに一意な実テーブルを作り、終了時に削除する。
func newIntegrationRepo(t *testing.T) *dynamo.TaskRepository {
	t.Helper()
	client := newLocalStackClient(t)
	ctx := context.Background()
	table := fmt.Sprintf("tasks-it-%s-%d", t.Name(), time.Now().UnixNano())

	_, err := client.CreateTable(ctx, &awsdynamodb.CreateTableInput{
		TableName:   &table,
		BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("id"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("id"), KeyType: types.KeyTypeHash},
		},
	})
	if err != nil {
		t.Fatalf("CreateTable: %v", err)
	}
	t.Cleanup(func() {
		_, _ = client.DeleteTable(context.Background(), &awsdynamodb.DeleteTableInput{TableName: &table})
	})

	waiter := awsdynamodb.NewTableExistsWaiter(client)
	if err := waiter.Wait(ctx, &awsdynamodb.DescribeTableInput{TableName: &table}, 30*time.Second); err != nil {
		t.Fatalf("テーブルがACTIVEにならない: %v", err)
	}
	return dynamo.NewTaskRepository(client, table)
}

func integrationTask(id string) domain.Task {
	title, _ := domain.NewTaskTitle("牛乳を買う")
	now := time.Date(2026, 7, 5, 12, 34, 56, 789000000, time.UTC)
	return domain.NewTask(id, title, now)
}

// T-010: 空テーブルのListは空スライス(fake契約と同一)
func TestIntegration_List_Empty(t *testing.T) {
	repo := newIntegrationRepo(t)
	tasks, err := repo.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 0 {
		t.Errorf("空のはずが %d 件", len(tasks))
	}
}

// T-010: Create→Get の往復でvalue object(TaskTitle/Status/時刻)が実DynamoDBでも保たれる
func TestIntegration_CreateGet_Roundtrip(t *testing.T) {
	repo := newIntegrationRepo(t)
	ctx := context.Background()
	want := integrationTask("id-1")

	if err := repo.Create(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(ctx, "id-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != want.ID || got.Title != want.Title || got.Status != want.Status {
		t.Errorf("往復で値が変わった: got %+v want %+v", got, want)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) || !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("時刻が保持されない: got %+v want %+v", got, want)
	}
}

// T-010: ListがCreate済みタスクを返す(Scanの実挙動)
func TestIntegration_List_ReturnsCreated(t *testing.T) {
	repo := newIntegrationRepo(t)
	ctx := context.Background()
	for _, id := range []string{"id-1", "id-2"} {
		if err := repo.Create(ctx, integrationTask(id)); err != nil {
			t.Fatal(err)
		}
	}
	tasks, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 {
		t.Errorf("2件のはずが %d 件", len(tasks))
	}
}

// T-010: 未存在IDのGetは port.ErrNotFound(fake契約と同一)
func TestIntegration_Get_NotFound(t *testing.T) {
	repo := newIntegrationRepo(t)
	_, err := repo.Get(context.Background(), "nope")
	if !errors.Is(err, port.ErrNotFound) {
		t.Errorf("port.ErrNotFound であるべき: %v", err)
	}
}

// T-010: 既存IDへのCreateは実DynamoDBの ConditionalCheckFailedException 経由で
// エラーになる(attribute_not_exists(id) の実挙動がfakeの模擬と一致すること)
func TestIntegration_Create_ExistingID(t *testing.T) {
	repo := newIntegrationRepo(t)
	ctx := context.Background()
	if err := repo.Create(ctx, integrationTask("id-1")); err != nil {
		t.Fatal(err)
	}

	err := repo.Create(ctx, integrationTask("id-1"))
	if err == nil {
		t.Fatal("既存IDへのCreateはエラーであるべき")
	}
	var condErr *types.ConditionalCheckFailedException
	if !errors.As(err, &condErr) {
		t.Errorf("実DynamoDBの ConditionalCheckFailedException 経由であるべき: %v", err)
	}
}

// T-010: Updateは既存タスクを更新し、未存在IDへのUpdateは実DynamoDBの
// ConditionalCheckFailedException が port.ErrNotFound に変換される(fake契約と同一)
func TestIntegration_Update(t *testing.T) {
	repo := newIntegrationRepo(t)
	ctx := context.Background()
	task := integrationTask("id-1")
	if err := repo.Create(ctx, task); err != nil {
		t.Fatal(err)
	}

	task.Status = domain.StatusDoing
	if err := repo.Update(ctx, task); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err := repo.Get(ctx, "id-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.StatusDoing {
		t.Errorf("Status = %v; want doing", got.Status)
	}

	missing := integrationTask("nope")
	if err := repo.Update(ctx, missing); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("未存在Updateは port.ErrNotFound であるべき: %v", err)
	}
}

// T-010: Deleteは削除し、未存在IDへのDeleteは port.ErrNotFound(fake契約と同一)
func TestIntegration_Delete(t *testing.T) {
	repo := newIntegrationRepo(t)
	ctx := context.Background()
	if err := repo.Create(ctx, integrationTask("id-1")); err != nil {
		t.Fatal(err)
	}

	if err := repo.Delete(ctx, "id-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.Get(ctx, "id-1"); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("削除後のGetは port.ErrNotFound であるべき: %v", err)
	}
	if err := repo.Delete(ctx, "id-1"); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("未存在Deleteは port.ErrNotFound であるべき: %v", err)
	}
}
