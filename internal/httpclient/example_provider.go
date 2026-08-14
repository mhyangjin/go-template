package httpclient

import (
	"context"
	"fmt"

	"go-template/configs"
)

// ExampleProvider는 Provider를 감싸 특정 외부 API 전용 호출을 노출하는 예시입니다.
// 외부 시스템마다 이런 provider를 하나씩 만들어 헤더/경로/DTO를 캡슐화하세요.
type ExampleProvider struct {
	provider *Provider
}

func NewExampleProvider(client *Client) *ExampleProvider {
	return &ExampleProvider{
		provider: NewProvider(client, configs.HTTPClientSettings.BaseURL),
	}
}

// Provider는 내부 범용 provider를 그대로 노출합니다.
// 임의 경로를 호출해야 할 때 사용하세요.
func (p *ExampleProvider) Provider() *Provider {
	return p.provider
}

type ExampleRequest struct {
	ID string `json:"id"`
}

type ExampleResponse struct {
	Code string           `json:"code"`
	Data []map[string]any `json:"data,omitempty"`
}

// GetExample은 헤더를 붙여 타입이 있는 요청/응답으로 POST를 호출하는 예시입니다.
func (p *ExampleProvider) GetExample(
	ctx context.Context,
	req *ExampleRequest,
) (*ExampleResponse, error) {
	headers := map[string]string{
		"x-api-key":    configs.HTTPClientSettings.APIKey,
		"Content-Type": "application/json;charset=UTF-8",
	}

	var resp ExampleResponse
	if err := p.provider.Post(
		ctx,
		"/api/example",
		headers,
		req,
		&resp,
	); err != nil {
		return nil, fmt.Errorf("get example: %w", err)
	}

	return &resp, nil
}
