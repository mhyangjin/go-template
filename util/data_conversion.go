package util

import (
	"encoding/base64"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// 문자열을 base64로 인코딩
func EncodeToBase64(input string) string {
	return base64.StdEncoding.EncodeToString([]byte(input))
}

func RemoveEmptyStringFields(m map[string]types.AttributeValue) {
	for k, v := range m {
		if v == nil {
			delete(m, k)
			continue
		}
		switch val := v.(type) {
		case *types.AttributeValueMemberS:
			if val.Value == "" {
				delete(m, k)
			}
		case *types.AttributeValueMemberM:
			RemoveEmptyStringFields(val.Value)
		case *types.AttributeValueMemberL:
			// 리스트 내부의 맵도 재귀적으로 처리
			for _, item := range val.Value {
				if m2, ok := item.(*types.AttributeValueMemberM); ok {
					RemoveEmptyStringFields(m2.Value)
				}
			}
		}
	}
}
