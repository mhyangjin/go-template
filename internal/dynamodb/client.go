package db

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"go-template/configs"
	"go-template/logger"
	"net/http"
	"sync"
)

var (
	once         sync.Once
	dynamoClient *dynamodb.Client
	initErr      error
)

// InitDynamo 초기화 (앱 시작 시 1회 호출)
func InitDynamo() error {
	once.Do(func() {
		var cfg aws.Config
		loaders := []func(*config.LoadOptions) error{
			config.WithRegion(configs.DynamoSettings.Region),
		}
		if configs.DynamoSettings.AccessKeyID != "" {
			loaders = append(loaders,
				config.WithCredentialsProvider(
					aws.NewCredentialsCache(
						credentials.NewStaticCredentialsProvider(
							configs.DynamoSettings.AccessKeyID,
							configs.DynamoSettings.SecretAccessKey,
							configs.DynamoSettings.SessionToken,
						),
					),
				),
			)
		}

		var err error
		cfg, err = config.LoadDefaultConfig(context.TODO(), loaders...)
		if err != nil {
			initErr = fmt.Errorf("failed to load dynamo config: %w", err)
			return
		}
		dynamoClient = dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
			if configs.DynamoSettings.Endpoint != "" {
				o.BaseEndpoint = aws.String(configs.DynamoSettings.Endpoint)
			}
		})
	})

	return initErr
}

// GetDynamo 재사용
func GetDynamo() *dynamodb.Client {
	if dynamoClient == nil {
		logger.Fatal("dynamodb client not initialized")
	}
	return dynamoClient
}

// 선택: 애플리케이션 종료 시 Idle 커넥션 정리 (필수 아님)
func CloseIdle() {
	if tr, ok := http.DefaultTransport.(*http.Transport); ok {
		tr.CloseIdleConnections()
	}
}
