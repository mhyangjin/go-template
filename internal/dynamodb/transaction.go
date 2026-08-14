package db

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Transaction은 TransactWriteItems를 구성하는 도우미입니다.
type Transaction struct {
	client *dynamodb.Client
	items  []types.TransactWriteItem
}

// NewTransaction 생성자
func NewTransaction(client *dynamodb.Client) *Transaction {
	return &Transaction{
		client: client,
		items:  make([]types.TransactWriteItem, 0),
	}
}

// Put을 트랜잭션에 추가합니다.
// exprAttrNames 및 exprAttrValues는 nil 가능. exprAttrValues의 키는 ":val" 형태로 전달하면 됩니다.
func (t *Transaction) Put(table string, item interface{}, conditionExpression string, exprAttrNames map[string]string, exprAttrValues map[string]interface{}) error {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("marshal put item: %w", err)
	}

	var exprVals map[string]types.AttributeValue
	if exprAttrValues != nil {
		ev, err := attributevalue.MarshalMap(exprAttrValues)
		if err != nil {
			return fmt.Errorf("marshal put expression values: %w", err)
		}
		exprVals = ev
	}

	put := &types.Put{
		TableName: aws.String(table),
		Item:      av,
	}
	if conditionExpression != "" {
		put.ConditionExpression = aws.String(conditionExpression)
	}
	if exprAttrNames != nil {
		put.ExpressionAttributeNames = exprAttrNames
	}
	if exprVals != nil {
		put.ExpressionAttributeValues = exprVals
	}

	t.items = append(t.items, types.TransactWriteItem{Put: put})
	return nil
}

// Delete을 트랜잭션에 추가합니다.
// key는 파티션/정렬 키를 포함하는 map[string]interface{} 형태여야 합니다.
func (t *Transaction) Delete(table string, key map[string]interface{}, conditionExpression string, exprAttrNames map[string]string, exprAttrValues map[string]interface{}) error {
	keyMap, err := attributevalue.MarshalMap(key)
	if err != nil {
		return fmt.Errorf("marshal delete key: %w", err)
	}

	var exprVals map[string]types.AttributeValue
	if exprAttrValues != nil {
		ev, err := attributevalue.MarshalMap(exprAttrValues)
		if err != nil {
			return fmt.Errorf("marshal delete expression values: %w", err)
		}
		exprVals = ev
	}

	del := &types.Delete{
		TableName: aws.String(table),
		Key:       keyMap,
	}
	if conditionExpression != "" {
		del.ConditionExpression = aws.String(conditionExpression)
	}
	if exprAttrNames != nil {
		del.ExpressionAttributeNames = exprAttrNames
	}
	if exprVals != nil {
		del.ExpressionAttributeValues = exprVals
	}

	t.items = append(t.items, types.TransactWriteItem{Delete: del})
	return nil
}

// Update을 트랜잭션에 추가합니다.
// updateExpression은 반드시 제공되어야 합니다. key는 map[string]interface{} 형태.
func (t *Transaction) Update(item DynamoUpdateItem) error {
	keyMap, err := attributevalue.MarshalMap(item.Key())
	if err != nil {
		return fmt.Errorf("marshal update key: %w", err)
	}

	builder := expression.NewBuilder().WithUpdate(item.UpdateExpression())
	//if condition.IsSet() {
	//	builder = builder.WithCondition(condition)
	//}

	expr, err := builder.Build()
	if err != nil {
		return fmt.Errorf("build update expression: %w", err)
	}

	upd := &types.Update{
		TableName:                 aws.String(item.TableName()),
		Key:                       keyMap,
		UpdateExpression:          expr.Update(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	}

	//if condition.IsSet() && expr.Condition() != nil {
	//	upd.ConditionExpression = expr.Condition()
	//}

	t.items = append(t.items, types.TransactWriteItem{Update: upd})
	return nil
}

// Commit은 누적된 항목들로 TransactWriteItems를 호출합니다.
func (t *Transaction) Commit(ctx context.Context) error {
	if len(t.items) == 0 {
		return fmt.Errorf("no transact items to commit")
	}

	_, err := t.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: t.items,
	})
	if err != nil {
		return fmt.Errorf("transact write items: %w", err)
	}

	// 성공 시 내부 슬라이스 비우기
	t.items = t.items[:0]
	return nil
}

// Reset은 누적된 트랜잭션 항목을 취소합니다.
func (t *Transaction) Reset() {
	t.items = t.items[:0]
}
