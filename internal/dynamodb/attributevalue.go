package db

import (
	"fmt"
	"time"

	"go-template/configs"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// MarshalWithTTL은 item을 AttributeValue 맵으로 변환하고 TTL 속성을 주입합니다.
// ttlAttr이 비어 있으면 configs.DynamoSettings.TTLAttribute를 사용합니다.
// expireAt은 unix epoch(초)이며, 0 이하이면 TTL 속성을 주입하지 않습니다.
func MarshalWithTTL(item any, ttlAttr string, expireAt int64) (map[string]types.AttributeValue, error) {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return nil, fmt.Errorf("marshal item: %w", err)
	}

	if expireAt <= 0 {
		return av, nil
	}

	if ttlAttr == "" {
		ttlAttr = configs.DynamoSettings.TTLAttribute
	}
	if ttlAttr == "" {
		return av, nil
	}

	av[ttlAttr] = &types.AttributeValueMemberN{
		Value: fmt.Sprintf("%d", expireAt),
	}
	return av, nil
}

// MarshalWithDefaultTTL은 configs.DynamoSettings의 TTL 속성 이름과
// 만료 일수를 사용해 MarshalWithTTL을 호출합니다.
func MarshalWithDefaultTTL(item any) (map[string]types.AttributeValue, error) {
	return MarshalWithTTL(
		item,
		configs.DynamoSettings.TTLAttribute,
		TTLFromNow(configs.DynamoSettings.ItemExpireDays),
	)
}

// TTLFromNow는 지금부터 days일 후의 unix epoch(초)를 반환합니다.
// days가 0 이하이면 0을 반환하여 TTL을 사용하지 않음을 나타냅니다.
func TTLFromNow(days int) int64 {
	if days <= 0 {
		return 0
	}
	return time.Now().Unix() + int64(days)*86400
}
