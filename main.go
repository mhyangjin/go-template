package main

import (
	"context"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go-template/configs"
	db "go-template/internal/dynamodb"
	"go-template/internal/httpclient"
	mykinesis "go-template/internal/kinesis"
	"go-template/internal/sqs"
	"go-template/logger"
	"go-template/router"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/kinesis"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/gin-gonic/gin"
)

func Init() error {
	// Load environment variables
	configs.LoadEnv()

	// Initialize logger
	logger.SetupLogger()
	logger.Debug("AppSettings:", configs.AppSettings)
	logger.Debug("DynamoSettings:", configs.DynamoSettings)
	logger.Debug("SQSConsumerSettings:", configs.SQSConsumerSettings)
	logger.Debug("HTTPClientSettings:", configs.HTTPClientSettings)
	logger.Debug("KinesisSettings:", configs.KinesisSettings)
	return nil
}

func main() {
	if err := Init(); err != nil {
		logger.Fatalf("failed to initialize: %v", err)
	}
	gin.SetMode(gin.ReleaseMode)
	r := router.SetupRouter()
	srv := &http.Server{
		Addr:    configs.AppSettings.Addr + ":" + configs.AppSettings.Port,
		Handler: r,
	}

	// HTTP 서버 시작
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("listen: %s\n", err)
		}
	}()

	awsCfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		logger.Fatalf("failed to load AWS config: %v", err)
	}

	// DynamoDB 클라이언트 초기화 및 Repository 생성
	if err := db.InitDynamo(); err != nil {
		logger.Fatal(err)
	}
	ddbClient := db.GetDynamo()
	repo := db.NewRepository(ddbClient)

	// 외부 API 호출용 HTTP 클라이언트
	httpClient := httpclient.NewClient(
		time.Duration(configs.HTTPClientSettings.Timeout)*time.Second,
		configs.HTTPClientSettings.MaxIdle,
	)
	exampleProvider := httpclient.NewExampleProvider(httpClient)

	// Kinesis publisher
	kinesisClient := kinesis.NewFromConfig(awsCfg)
	publisher := mykinesis.NewPublisher(configs.KinesisSettings.StreamName, kinesisClient)

	handler := sqs.NewExampleHandler(repo, publisher, exampleProvider)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	// SQS 큐 이름이 설정된 경우에만 컨슈머를 실행합니다.
	// 큐 없이 HTTP 서버만 띄우고 싶으면 SQS_QUEUE_NAME을 비워두세요.
	if queueName := configs.SQSConsumerSettings.QueueName; queueName != "" {
		sqsClient := awssqs.NewFromConfig(awsCfg)
		out, err := sqsClient.GetQueueUrl(ctx, &awssqs.GetQueueUrlInput{
			QueueName: aws.String(queueName),
		})
		if err != nil {
			logger.Fatalf("failed to get SQS queue URL: %v", err)
		}

		queueURL := aws.ToString(out.QueueUrl)
		logger.Infof("SQS queue URL: %s", queueURL)

		consumer := sqs.NewConsumer(
			sqsClient,
			queueURL,
			configs.SQSConsumerSettings.WorkerCount,
			configs.SQSConsumerSettings.MaxNumberOfMessages,
			configs.SQSConsumerSettings.WaitTimeSeconds,
			configs.SQSConsumerSettings.VisibilityTimeout,
			time.Duration(configs.SQSConsumerSettings.ReceiveBackoff)*time.Second,
			handler,
		)

		wg.Add(1)
		go func() {
			defer wg.Done()
			consumer.Run(ctx)
		}()
	} else {
		logger.Info("SQS_QUEUE_NAME is empty, skipping SQS consumer")
	}

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Fatalf("Server forced to shutdown: %s", err)
	}

	wg.Wait()
	publisher.Close()
	db.CloseIdle()
	httpClient.Close()
	logger.Info("Server exiting")
}
