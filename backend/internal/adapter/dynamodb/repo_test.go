package dynamodb_test

import (
	"context"
	"errors"
	"testing"
	"time"

	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dynamo "kanban/internal/adapter/dynamodb"
	"kanban/internal/domain"
	"kanban/internal/port"
)

// fakeClient は dynamo.Client(narrow interface)のインメモリ実装。
// 実AWSは呼ばない(チケットT-007の制約)。条件式 attribute_exists(id) を模擬する。
type fakeClient struct {
	items map[string]map[string]types.AttributeValue
}

func newFakeClient() *fakeClient {
	return &fakeClient{items: map[string]map[string]types.AttributeValue{}}
}

func itemID(item map[string]types.AttributeValue) string {
	if v, ok := item["id"].(*types.AttributeValueMemberS); ok {
		return v.Value
	}
	return ""
}

func keyID(key map[string]types.AttributeValue) string { return itemID(key) }

func (f *fakeClient) Scan(_ context.Context, _ *awsdynamodb.ScanInput, _ ...func(*awsdynamodb.Options)) (*awsdynamodb.ScanOutput, error) {
	out := &awsdynamodb.ScanOutput{}
	for _, item := range f.items {
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func (f *fakeClient) GetItem(_ context.Context, in *awsdynamodb.GetItemInput, _ ...func(*awsdynamodb.Options)) (*awsdynamodb.GetItemOutput, error) {
	item, ok := f.items[keyID(in.Key)]
	if !ok {
		return &awsdynamodb.GetItemOutput{}, nil // DynamoDBは未存在でもエラーにしない
	}
	return &awsdynamodb.GetItemOutput{Item: item}, nil
}

func (f *fakeClient) PutItem(_ context.Context, in *awsdynamodb.PutItemInput, _ ...func(*awsdynamodb.Options)) (*awsdynamodb.PutItemOutput, error) {
	id := itemID(in.Item)
	if in.ConditionExpression != nil {
		_, exists := f.items[id]
		switch *in.ConditionExpression {
		case "attribute_exists(id)":
			if !exists {
				return nil, &types.ConditionalCheckFailedException{}
			}
		case "attribute_not_exists(id)":
			if exists {
				return nil, &types.ConditionalCheckFailedException{}
			}
		}
	}
	f.items[id] = in.Item
	return &awsdynamodb.PutItemOutput{}, nil
}

func (f *fakeClient) DeleteItem(_ context.Context, in *awsdynamodb.DeleteItemInput, _ ...func(*awsdynamodb.Options)) (*awsdynamodb.DeleteItemOutput, error) {
	id := keyID(in.Key)
	if in.ConditionExpression != nil && *in.ConditionExpression == "attribute_exists(id)" {
		if _, ok := f.items[id]; !ok {
			return nil, &types.ConditionalCheckFailedException{}
		}
	}
	delete(f.items, id)
	return &awsdynamodb.DeleteItemOutput{}, nil
}

func newRepo() (*dynamo.TaskRepository, *fakeClient) {
	f := newFakeClient()
	return dynamo.NewTaskRepository(f, "tasks-test"), f
}

func sampleTask(id string) domain.Task {
	title, _ := domain.NewTaskTitle("牛乳を買う")
	now := time.Date(2026, 7, 5, 12, 34, 56, 0, time.UTC)
	task := domain.NewTask(id, title, now)
	return task
}

// T-007: 空テーブルのListは空スライス
func TestList_Empty(t *testing.T) {
	repo, _ := newRepo()
	tasks, err := repo.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 0 {
		t.Errorf("空のはずが %d 件", len(tasks))
	}
}

// T-007: Create→Get の往復でvalue object(TaskTitle/Status/時刻)が保たれる
func TestCreateGet_Roundtrip(t *testing.T) {
	repo, _ := newRepo()
	ctx := context.Background()
	want := sampleTask("id-1")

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

// T-007: 未存在IDのGetは port.ErrNotFound
func TestGet_NotFound(t *testing.T) {
	repo, _ := newRepo()
	_, err := repo.Get(context.Background(), "nope")
	if !errors.Is(err, port.ErrNotFound) {
		t.Errorf("port.ErrNotFound であるべき: %v", err)
	}
}

// T-007: Updateは既存タスクの状態を更新し、未存在なら port.ErrNotFound
func TestUpdate(t *testing.T) {
	repo, _ := newRepo()
	ctx := context.Background()
	task := sampleTask("id-1")
	if err := repo.Create(ctx, task); err != nil {
		t.Fatal(err)
	}

	task.Status = domain.StatusDoing
	if err := repo.Update(ctx, task); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, _ := repo.Get(ctx, "id-1")
	if got.Status != domain.StatusDoing {
		t.Errorf("Status = %v; want doing", got.Status)
	}

	missing := sampleTask("nope")
	if err := repo.Update(ctx, missing); !errors.Is(err, port.ErrNotFound) {
		t.Errorf("未存在Updateは port.ErrNotFound であるべき: %v", err)
	}
}

// T-007: Deleteは削除し、未存在なら port.ErrNotFound
func TestDelete(t *testing.T) {
	repo, _ := newRepo()
	ctx := context.Background()
	if err := repo.Create(ctx, sampleTask("id-1")); err != nil {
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

// T-007: 壊れたitem(titleがドメイン制約違反)はListでエラーになる(黙って欠落させない)
func TestList_CorruptItem(t *testing.T) {
	repo, f := newRepo()
	f.items["bad"] = map[string]types.AttributeValue{
		"id":        &types.AttributeValueMemberS{Value: "bad"},
		"title":     &types.AttributeValueMemberS{Value: ""},
		"status":    &types.AttributeValueMemberS{Value: "todo"},
		"createdAt": &types.AttributeValueMemberS{Value: "2026-07-05T00:00:00Z"},
		"updatedAt": &types.AttributeValueMemberS{Value: "2026-07-05T00:00:00Z"},
	}
	if _, err := repo.List(context.Background()); err == nil {
		t.Error("不正itemは黙って通さずエラーにすべき")
	}
}
