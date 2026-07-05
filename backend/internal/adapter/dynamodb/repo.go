// Package dynamodb は TaskRepository の DynamoDB 実装(本番用アダプタ)。
// 実AWSへの接続はテスト対象外(T-007スコープ外)。narrow interface(Client)を
// 経由することで、テストではaws-sdk-go-v2の*dynamodb.Clientを使わずfakeで検証できる。
package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"kanban/internal/domain"
	"kanban/internal/port"
)

// Client は *dynamodb.Client のうち本アダプタが使うメソッドだけを切り出した
// narrow interface。単体テストではAWSに接続せず、これを満たすfakeで検証する。
type Client interface {
	Scan(ctx context.Context, params *awsdynamodb.ScanInput, optFns ...func(*awsdynamodb.Options)) (*awsdynamodb.ScanOutput, error)
	GetItem(ctx context.Context, params *awsdynamodb.GetItemInput, optFns ...func(*awsdynamodb.Options)) (*awsdynamodb.GetItemOutput, error)
	PutItem(ctx context.Context, params *awsdynamodb.PutItemInput, optFns ...func(*awsdynamodb.Options)) (*awsdynamodb.PutItemOutput, error)
	DeleteItem(ctx context.Context, params *awsdynamodb.DeleteItemInput, optFns ...func(*awsdynamodb.Options)) (*awsdynamodb.DeleteItemOutput, error)
}

// TaskRepository は port.TaskRepository の DynamoDB 実装。
// テーブルは id(S)をパーティションキーとする単純なフラットスキーマ
// (id/title/status/createdAt/updatedAt すべて文字列属性)。
type TaskRepository struct {
	client Client
	table  string
}

// NewTaskRepository は DynamoDB テーブル名を束ねたリポジトリを作る。
func NewTaskRepository(client Client, table string) *TaskRepository {
	return &TaskRepository{client: client, table: table}
}

// timeLayout は往復でtime.Equalが成立するRFC3339Nano表現。
const timeLayout = time.RFC3339Nano

func toItem(t domain.Task) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"id":        &types.AttributeValueMemberS{Value: t.ID},
		"title":     &types.AttributeValueMemberS{Value: string(t.Title)},
		"status":    &types.AttributeValueMemberS{Value: string(t.Status)},
		"createdAt": &types.AttributeValueMemberS{Value: t.CreatedAt.UTC().Format(timeLayout)},
		"updatedAt": &types.AttributeValueMemberS{Value: t.UpdatedAt.UTC().Format(timeLayout)},
	}
}

// stringAttr はitemから文字列属性を取り出す。属性が欠落/型不一致ならエラー。
func stringAttr(item map[string]types.AttributeValue, key string) (string, error) {
	v, ok := item[key]
	if !ok {
		return "", fmt.Errorf("属性 %q がありません", key)
	}
	s, ok := v.(*types.AttributeValueMemberS)
	if !ok {
		return "", fmt.Errorf("属性 %q が文字列ではありません", key)
	}
	return s.Value, nil
}

// fromItem はDynamoDBのitem(AttributeValue表現)をdomain.Taskへ検証付きで復元する。
// title/statusはvalue objectのコンストラクタ経由で検証し、不正なitemは黙って落とさず
// エラーを返す(T-007の受入基準)。
func fromItem(item map[string]types.AttributeValue) (domain.Task, error) {
	id, err := stringAttr(item, "id")
	if err != nil {
		return domain.Task{}, err
	}
	titleStr, err := stringAttr(item, "title")
	if err != nil {
		return domain.Task{}, err
	}
	title, err := domain.NewTaskTitle(titleStr)
	if err != nil {
		return domain.Task{}, fmt.Errorf("id=%s: %w", id, err)
	}
	statusStr, err := stringAttr(item, "status")
	if err != nil {
		return domain.Task{}, err
	}
	status, err := domain.ParseStatus(statusStr)
	if err != nil {
		return domain.Task{}, fmt.Errorf("id=%s: %w", id, err)
	}
	createdAtStr, err := stringAttr(item, "createdAt")
	if err != nil {
		return domain.Task{}, err
	}
	createdAt, err := time.Parse(timeLayout, createdAtStr)
	if err != nil {
		return domain.Task{}, fmt.Errorf("id=%s: createdAtの形式が不正です: %w", id, err)
	}
	updatedAtStr, err := stringAttr(item, "updatedAt")
	if err != nil {
		return domain.Task{}, err
	}
	updatedAt, err := time.Parse(timeLayout, updatedAtStr)
	if err != nil {
		return domain.Task{}, fmt.Errorf("id=%s: updatedAtの形式が不正です: %w", id, err)
	}
	return domain.Task{
		ID:        id,
		Title:     title,
		Status:    status,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

// List は全タスクを返す。不正なitemが混ざっている場合は黙って欠落させずエラーにする。
func (r *TaskRepository) List(ctx context.Context) ([]domain.Task, error) {
	out, err := r.client.Scan(ctx, &awsdynamodb.ScanInput{TableName: &r.table})
	if err != nil {
		return nil, fmt.Errorf("dynamodb Scan: %w", err)
	}
	tasks := make([]domain.Task, 0, len(out.Items))
	for _, item := range out.Items {
		task, err := fromItem(item)
		if err != nil {
			return nil, fmt.Errorf("List: 不正なitem: %w", err)
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

// Create はタスクを新規作成する。既存IDへの上書きは attribute_not_exists(id) で防止する。
func (r *TaskRepository) Create(ctx context.Context, task domain.Task) error {
	cond := "attribute_not_exists(id)"
	_, err := r.client.PutItem(ctx, &awsdynamodb.PutItemInput{
		TableName:           &r.table,
		Item:                toItem(task),
		ConditionExpression: &cond,
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return fmt.Errorf("id=%s は既に存在します: %w", task.ID, err)
		}
		return fmt.Errorf("dynamodb PutItem: %w", err)
	}
	return nil
}

// Get はIDでタスクを取得する。見つからない場合は port.ErrNotFound を返す。
func (r *TaskRepository) Get(ctx context.Context, id string) (domain.Task, error) {
	out, err := r.client.GetItem(ctx, &awsdynamodb.GetItemInput{
		TableName: &r.table,
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return domain.Task{}, fmt.Errorf("dynamodb GetItem: %w", err)
	}
	if len(out.Item) == 0 {
		return domain.Task{}, port.ErrNotFound
	}
	task, err := fromItem(out.Item)
	if err != nil {
		return domain.Task{}, fmt.Errorf("Get: 不正なitem: %w", err)
	}
	return task, nil
}

// Update は既存タスクを更新する。見つからない場合は port.ErrNotFound を返す
// (レビュー T-004: ConditionExpression attribute_exists(id) による条件付き書き込み)。
func (r *TaskRepository) Update(ctx context.Context, task domain.Task) error {
	cond := "attribute_exists(id)"
	_, err := r.client.PutItem(ctx, &awsdynamodb.PutItemInput{
		TableName:           &r.table,
		Item:                toItem(task),
		ConditionExpression: &cond,
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return port.ErrNotFound
		}
		return fmt.Errorf("dynamodb PutItem: %w", err)
	}
	return nil
}

// Delete はIDでタスクを削除する。見つからない場合は port.ErrNotFound を返す
// (ConditionExpression attribute_exists(id) による条件付き削除)。
func (r *TaskRepository) Delete(ctx context.Context, id string) error {
	cond := "attribute_exists(id)"
	_, err := r.client.DeleteItem(ctx, &awsdynamodb.DeleteItemInput{
		TableName: &r.table,
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
		ConditionExpression: &cond,
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return port.ErrNotFound
		}
		return fmt.Errorf("dynamodb DeleteItem: %w", err)
	}
	return nil
}
