package sqs

import (
	"context"

	db "go-template/internal/dynamodb"
	"go-template/internal/httpclient"
	"go-template/internal/kinesis"
	"go-template/logger"

	"github.com/aws/aws-sdk-go-v2/aws"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

// ExampleHandler는 Handler 인터페이스 구현 예시입니다.
// 필요한 의존성만 남기고 Handle 안에 비즈니스 로직을 작성하세요.
type ExampleHandler struct {
	repo      db.Repository
	publisher *kinesis.Publisher
	http      *httpclient.ExampleProvider
}

func NewExampleHandler(
	repo db.Repository,
	publisher *kinesis.Publisher,
	http *httpclient.ExampleProvider,
) *ExampleHandler {
	return &ExampleHandler{
		repo:      repo,
		publisher: publisher,
		http:      http,
	}
}

// Handle은 SQS 메시지 한 건을 처리합니다.
// nil을 반환하면 컨슈머가 메시지를 삭제하고, error를 반환하면 삭제하지 않아
// visibility timeout 이후 재처리됩니다.
func (h *ExampleHandler) Handle(ctx context.Context, msg sqstypes.Message) error {
	logger.Infof(
		"received message id=%s body=%s",
		aws.ToString(msg.MessageId),
		aws.ToString(msg.Body),
	)

	// TODO: 비즈니스 로직 구현
	//   - 메시지 파싱:      json.Unmarshal([]byte(aws.ToString(msg.Body)), &yourType)
	//   - DynamoDB 저장:    h.repo.PutItem(ctx, table, item)
	//                       tx := h.repo.NewTransaction(); tx.Update(item); tx.Commit(ctx)
	//   - Kinesis 발행:     h.publisher.Publish(ctx, partitionKey, eventName, version, payload)
	//   - 외부 API 호출:    h.http.GetExample(ctx, &httpclient.ExampleRequest{...})

	return nil
}
