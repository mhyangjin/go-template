package db

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// Repository는 DynamoDB 작업을 추상화한 인터페이스입니다.
type Repository interface {
	PutItem(ctx context.Context, table string, item interface{}) error
	GetItem(ctx context.Context, table string, keyName string, key interface{}, out interface{}) error
	DeleteItem(ctx context.Context, table string, keyName string, key interface{}) error
	QueryByIndex(ctx context.Context, table string, indexName string, keyName string, key interface{}, out interface{}) error
	TransactWrite(ctx context.Context, tx *Transaction) error
	NewTransaction() *Transaction
}

// DynamoRepository는 DynamoDB 클라이언트를 감싼 구현입니다.
type DynamoRepository struct {
	client *dynamodb.Client
}

// NewRepository는 DynamoRepository를 생성합니다.
func NewRepository(client *dynamodb.Client) *DynamoRepository {
	return &DynamoRepository{
		client: client,
	}
}

func (r *DynamoRepository) NewTransaction() *Transaction {
	return NewTransaction(r.client)
}

// PutItem은 주어진 객체를 DynamoDB에 저장합니다.
func (r *DynamoRepository) PutItem(ctx context.Context, table string, item interface{}) error {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("marshal item: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(table),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("put item: %w", err)
	}
	return nil
}

// GetItem은 키로 항목을 조회하여 out으로 언마샬합니다.
// keyName은 파티션 키(또는 유니크 키) 이름입니다.
func (r *DynamoRepository) GetItem(ctx context.Context, table string, keyName string, key interface{}, out interface{}) error {
	keyMap, err := attributevalue.MarshalMap(map[string]interface{}{keyName: key})
	if err != nil {
		return fmt.Errorf("marshal key: %w", err)
	}

	res, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(table),
		Key:       keyMap,
	})
	if err != nil {
		return fmt.Errorf("get item: %w", err)
	}
	if res.Item == nil {
		return fmt.Errorf("item not found")
	}

	if err := attributevalue.UnmarshalMap(res.Item, out); err != nil {
		return fmt.Errorf("unmarshal item: %w", err)
	}
	return nil
}

// DeleteItem은 키로 항목을 삭제합니다.
func (r *DynamoRepository) DeleteItem(ctx context.Context, table string, keyName string, key interface{}) error {
	keyMap, err := attributevalue.MarshalMap(map[string]interface{}{keyName: key})
	if err != nil {
		return fmt.Errorf("marshal key: %w", err)
	}

	_, err = r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(table),
		Key:       keyMap,
	})
	if err != nil {
		return fmt.Errorf("delete item: %w", err)
	}
	return nil
}

// QueryByIndex는 인덱스(또는 기본 테이블)를 사용해 KeyCondition으로 조회하고 결과를 out(slice)에 언마샬합니다.
// out은 반드시 슬라이스 포인터여야 합니다.
func (r *DynamoRepository) QueryByIndex(ctx context.Context, table string, indexName string, keyName string, key interface{}, out interface{}) error {
	cond := expression.KeyEqual(expression.Key(keyName), expression.Value(key))
	expr, err := expression.NewBuilder().WithKeyCondition(cond).Build()
	if err != nil {
		return fmt.Errorf("build expression: %w", err)
	}

	input := &dynamodb.QueryInput{
		TableName:                 aws.String(table),
		KeyConditionExpression:    expr.KeyCondition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	}
	if indexName != "" {
		input.IndexName = aws.String(indexName)
	}

	res, err := r.client.Query(ctx, input)
	if err != nil {
		return fmt.Errorf("query: %w", err)
	}

	if err := attributevalue.UnmarshalListOfMaps(res.Items, out); err != nil {
		return fmt.Errorf("unmarshal items: %w", err)
	}
	return nil
}

func (r *DynamoRepository) TransactWrite(ctx context.Context, tx *Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction is nil")
	}

	return tx.Commit(ctx)
}
