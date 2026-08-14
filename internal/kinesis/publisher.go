package kinesis

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kinesis"
)

type Publisher struct {
	client *kinesis.Client
	stream string

	mu     sync.RWMutex
	closed bool
}

// EventEnvelope는 스트림에 실리는 공통 래퍼입니다.
// Data에는 도메인 페이로드가 JSON으로 직렬화되어 들어갑니다.
type EventEnvelope struct {
	EventType  string          `json:"event_type"`
	OccurredAt string          `json:"occurred_at"`
	Version    string          `json:"version"`
	Data       json.RawMessage `json:"data"`
}

func NewPublisher(streamName string, client *kinesis.Client) *Publisher {
	return &Publisher{
		client: client,
		stream: streamName,
	}
}

// Publish는 payload를 EventEnvelope로 감싸 스트림에 발행합니다.
func (p *Publisher) Publish(
	ctx context.Context,
	partitionKey string,
	eventName string,
	version string,
	payload any,
) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	event := EventEnvelope{
		EventType:  eventName,
		OccurredAt: time.Now().UTC().Format(time.RFC3339Nano),
		Version:    version,
		Data:       data,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	return p.PublishRaw(ctx, partitionKey, body)
}

// PublishRaw는 래핑 없이 원본 바이트를 그대로 발행합니다.
func (p *Publisher) PublishRaw(
	ctx context.Context,
	partitionKey string,
	data []byte,
) error {
	p.mu.RLock()
	closed := p.closed
	p.mu.RUnlock()

	if closed {
		return fmt.Errorf("publisher is closed")
	}

	_, err := p.client.PutRecord(ctx, &kinesis.PutRecordInput{
		StreamName:   aws.String(p.stream),
		PartitionKey: aws.String(partitionKey),
		Data:         data,
	})
	if err != nil {
		return fmt.Errorf("put record: %w", err)
	}

	return nil
}

func (p *Publisher) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.closed = true
}
