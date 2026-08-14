package db

import (
	"fmt"
	"reflect"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// UpdateWithExpression은 expression.UpdateBuilder(및 optional condition)를 받아
// UpdateExpression, ExpressionAttributeNames, ExpressionAttributeValues를 생성해 트랜잭션에 추가합니다.
// key는 map[string]interface{} 형태여야 합니다.
func (t *Transaction) UpdateWithExpression(table string, key map[string]interface{}, upd expression.UpdateBuilder, cond expression.ConditionBuilder) error {
	// 업데이트 빌더가 비어있으면 에러
	if reflect.DeepEqual(upd, expression.UpdateBuilder{}) {
		return fmt.Errorf("update builder required")
	}

	keyMap, err := attributevalue.MarshalMap(key)
	if err != nil {
		return fmt.Errorf("marshal update key: %w", err)
	}

	// 빌더 구성
	b := expression.NewBuilder().WithUpdate(upd)
	if !reflect.DeepEqual(cond, expression.ConditionBuilder{}) {
		b = b.WithCondition(cond)
	}

	expr, err := b.Build()
	if err != nil {
		return fmt.Errorf("build update expression: %w", err)
	}

	updItem := &types.Update{
		TableName:                 aws.String(table),
		Key:                       keyMap,
		UpdateExpression:          expr.Update(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	}
	// ConditionExpression은 expression.Builder에 포함되어 있으므로 별도 설정 불필요

	t.items = append(t.items, types.TransactWriteItem{Update: updItem})
	return nil
}
