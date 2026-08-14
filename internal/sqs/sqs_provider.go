package sqs

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

type Provider struct {
	client   *sqs.Client
	queueURL string
}

func NewProvider(client *sqs.Client, queueURL string) *Provider {
	return &Provider{
		client:   client,
		queueURL: queueURL,
	}
}

func (p *Provider) QueueURL() string {
	return p.queueURL
}

func (p *Provider) ReceiveMessage(ctx context.Context, maxMessages int32, waitTimeSeconds int32) ([]sqstypes.Message, error) {
	input := &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(p.queueURL),
		MaxNumberOfMessages: maxMessages,
		WaitTimeSeconds:     waitTimeSeconds,
		MessageAttributeNames: []string{
			"All",
		},
	}
	out, err := p.client.ReceiveMessage(ctx, input)
	if err != nil {
		return nil, err
	}
	return out.Messages, nil
}

func (p *Provider) DeleteMessage(ctx context.Context, receiptHandle string) error {
	_, err := p.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(p.queueURL),
		ReceiptHandle: aws.String(receiptHandle),
	})
	return err
}

func (p *Provider) ChangeMessageVisibility(ctx context.Context, receiptHandle string, visibilityTimeout int32) error {
	_, err := p.client.ChangeMessageVisibility(ctx, &sqs.ChangeMessageVisibilityInput{
		QueueUrl:          aws.String(p.queueURL),
		ReceiptHandle:     aws.String(receiptHandle),
		VisibilityTimeout: visibilityTimeout,
	})
	return err
}

func (p *Provider) SendMessage(ctx context.Context, body string, delaySeconds int32, attributes map[string]string) (string, error) {
	msgAttrs := make(map[string]sqstypes.MessageAttributeValue, len(attributes))
	for k, v := range attributes {
		msgAttrs[k] = sqstypes.MessageAttributeValue{
			DataType:    aws.String("String"),
			StringValue: aws.String(v),
		}
	}

	input := &sqs.SendMessageInput{
		QueueUrl:          aws.String(p.queueURL),
		MessageBody:       aws.String(body),
		DelaySeconds:      delaySeconds,
		MessageAttributes: msgAttrs,
	}

	out, err := p.client.SendMessage(ctx, input)
	if err != nil {
		return "", err
	}
	return aws.ToString(out.MessageId), nil
}

func (p *Provider) Client() *sqs.Client {
	return p.client
}
