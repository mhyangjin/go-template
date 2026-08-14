package kinesis

import (
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kinesis"
)

type Client struct {
	client *kinesis.Client
}

func NewClient(cfg aws.Config) *Client {
	return &Client{
		client: kinesis.NewFromConfig(cfg),
	}
}

func (c *Client) Client() *kinesis.Client {
	return c.client
}
