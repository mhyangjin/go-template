package sqs

import "github.com/aws/aws-sdk-go-v2/service/sqs"

type Factory struct {
	client *sqs.Client
}

func NewFactory(client *sqs.Client) *Factory {
	return &Factory{client: client}
}

func (f *Factory) Provider(queueURL string) *Provider {
	return NewProvider(f.client, queueURL)
}
