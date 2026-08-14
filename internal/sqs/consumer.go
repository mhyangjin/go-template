package sqs

import (
	"context"
	"errors"
	"go-template/logger"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

type Handler interface {
	Handle(ctx context.Context, msg sqstypes.Message) error
}

type Consumer struct {
	client      *sqs.Client
	queueURL    string
	workerCount int
	handler     Handler

	MaxNumberOfMessages int32
	WaitTimeSeconds     int32
	VisibilityTimeout   int32
	ReceiveBackoff      time.Duration
}

func NewConsumer(client *sqs.Client,
	queueURL string,
	workerCount int,
	MaxNumberOfMessages int32,
	WaitTimeSeconds int32,
	VisibilityTimeout int32,
	ReceiveBackoff time.Duration,
	handler Handler) *Consumer {
	if workerCount <= 0 {
		workerCount = 1
	}

	return &Consumer{
		client:              client,
		queueURL:            queueURL,
		workerCount:         workerCount,
		handler:             handler,
		MaxNumberOfMessages: MaxNumberOfMessages,
		WaitTimeSeconds:     WaitTimeSeconds,
		VisibilityTimeout:   VisibilityTimeout,
		ReceiveBackoff:      ReceiveBackoff,
	}
}

func (c *Consumer) Run(ctx context.Context) {
	logger.Info("sqs: consumer started")

	defer func() {
		logger.Infof("sqs: consumer exiting, ctx.Err=%v", ctx.Err())
	}()

	if c.client == nil {
		logger.Info("sqs: client is nil")
		return
	}
	if c.queueURL == "" {
		logger.Info("sqs: queueURL is empty")
		return
	}
	if c.handler == nil {
		logger.Info("sqs: handler is nil")
		return
	}

	var wg sync.WaitGroup
	for i := 0; i < c.workerCount; i++ {
		workerID := i + 1
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.worker(ctx, workerID)
		}()
	}

	<-ctx.Done()
	wg.Wait()
	logger.Info("sqs: consumer stopped")
}

func (c *Consumer) worker(ctx context.Context, workerID int) {
	logger.Infof("sqs: worker %d started", workerID)
	defer logger.Infof("sqs: worker %d stopped", workerID)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		resp, err := c.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:              aws.String(c.queueURL),
			MaxNumberOfMessages:   c.MaxNumberOfMessages,
			WaitTimeSeconds:       c.WaitTimeSeconds,
			VisibilityTimeout:     c.VisibilityTimeout,
			MessageAttributeNames: []string{"All"},
		})
		if err != nil {
			logger.Infof(
				"worker %d receive error: err=%v ctx.Err=%v",
				workerID,
				err,
				ctx.Err(),
			)

			if errors.Is(err, context.Canceled) ||
				errors.Is(err, context.DeadlineExceeded) ||
				ctx.Err() != nil {
				return
			}

			c.sleep(ctx, c.ReceiveBackoff)
			continue
		}
		logger.Debugf(
			"worker %d received %d messages",
			workerID,
			len(resp.Messages),
		)
		for _, msg := range resp.Messages {
			logger.Debugf(
				"worker %d processing message_id=%s",
				workerID,
				aws.ToString(msg.MessageId),
			)
			if ctx.Err() != nil {
				return
			}

			if err := c.handler.Handle(ctx, msg); err != nil {
				logger.Infof("sqs: worker %d handler error message_id=%s error=%v", workerID, aws.ToString(msg.MessageId), err)
				continue
			}

			if msg.ReceiptHandle == nil {
				logger.Infof("sqs: worker %d missing receipt handle message_id=%s", workerID, aws.ToString(msg.MessageId))
				continue
			}

			if err := c.deleteMessage(ctx, msg); err != nil {
				logger.Infof("sqs: worker %d delete error message_id=%s error=%v", workerID, aws.ToString(msg.MessageId), err)
			}
		}
	}
}

func (c *Consumer) deleteMessage(ctx context.Context, msg sqstypes.Message) error {
	_, err := c.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(c.queueURL),
		ReceiptHandle: msg.ReceiptHandle,
	})
	return err
}

func (c *Consumer) sleep(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}
