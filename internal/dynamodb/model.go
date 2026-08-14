package db

import (
	"go-template/configs"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
)

// DynamoUpdateItem 인터페이스는 Update 트랜잭션에 필요한 메서드를 정의합니다.
// Transaction.Update가 이 인터페이스를 받으므로, 트랜잭션으로 갱신할 아이템 타입은
// 아래 ExampleItem처럼 세 메서드를 구현하면 됩니다.
type DynamoUpdateItem interface {
	TableName() string
	Key() map[string]string
	UpdateExpression() expression.UpdateBuilder
}

// ExampleItem은 DynamoUpdateItem 구현 예시입니다.
// 실제 도메인 아이템 타입으로 교체해서 사용하세요.
type ExampleItem struct {
	PK        string `dynamodbav:"PK"`
	SK        string `dynamodbav:"SK"`
	Status    string `dynamodbav:"status"`
	UpdatedAt string `dynamodbav:"updated_at"`
}

func (i *ExampleItem) TableName() string {
	return configs.DynamoSettings.TableName
}

func (i *ExampleItem) Key() map[string]string {
	return map[string]string{
		"PK": i.PK,
		"SK": i.SK,
	}
}

func (i *ExampleItem) UpdateExpression() expression.UpdateBuilder {
	return expression.
		Set(expression.Name("status"), expression.Value(i.Status)).
		Set(expression.Name("updated_at"), expression.Value(i.UpdatedAt))
}
