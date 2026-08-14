package configs

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
)

type AppConfig struct {
	AppName    string
	AppVersion string
	LogLevel   string
	Addr       string
	Port       string
	AppEnv     string
}

type SQSConsumerConfig struct {
	QueueName           string
	WorkerCount         int
	MaxNumberOfMessages int32
	WaitTimeSeconds     int32
	VisibilityTimeout   int32
	ReceiveBackoff      int
}

type KinesisConfig struct {
	StreamName    string
	LocalTestMode string
}

type DynamoConfig struct {
	Region          string
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	TableName       string
	// TTLAttribute는 DynamoDB TTL로 지정한 속성 이름입니다.
	TTLAttribute string
	// ItemExpireDays는 TTL 속성에 넣을 만료 일수입니다.
	ItemExpireDays int
}

type HTTPClientConfig struct {
	BaseURL   string
	APIKey    string
	Timeout   int
	MaxIdle   int
	KeepAlive int
}

var AppSettings AppConfig
var DynamoSettings DynamoConfig
var SQSConsumerSettings SQSConsumerConfig
var HTTPClientSettings HTTPClientConfig
var KinesisSettings KinesisConfig

func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}
	AppSettings = AppConfig{
		AppName:    os.Getenv("APP_NAME"),
		AppVersion: os.Getenv("APP_VERSION"),
		LogLevel:   os.Getenv("LOG_LEVEL"),
		Addr:       os.Getenv("ADDR"),
		Port:       os.Getenv("PORT"),
		AppEnv:     os.Getenv("APP_ENV"),
	}
	KinesisSettings = KinesisConfig{
		StreamName:    os.Getenv("KINESIS_STREAM_NAME"),
		LocalTestMode: os.Getenv("KINESIS_LOCAL_TEST_MODE"),
	}
	HTTPClientSettings = HTTPClientConfig{
		BaseURL: os.Getenv("HTTP_BASE_URL"),
		APIKey:  os.Getenv("HTTP_API_KEY"),
		Timeout: func() int {
			val := os.Getenv("HTTP_TIMEOUT")
			if v, err := strconv.Atoi(val); err == nil {
				return v
			}
			return 10
		}(),
		MaxIdle: func() int {
			val := os.Getenv("HTTP_MAX_IDLE")
			if v, err := strconv.Atoi(val); err == nil {
				return v
			}
			return 100
		}(),
		KeepAlive: func() int {
			val := os.Getenv("HTTP_KEEP_ALIVE")
			if v, err := strconv.Atoi(val); err == nil {
				return v
			}
			return 30
		}(),
	}

	SQSConsumerSettings = SQSConsumerConfig{
		QueueName: os.Getenv("SQS_QUEUE_NAME"),
		WorkerCount: func() int {
			val := os.Getenv("SQS_WORKER_COUNT")
			if v, err := strconv.Atoi(val); err == nil {
				return v
			}
			return 1
		}(),
		MaxNumberOfMessages: func() int32 {
			val := os.Getenv("SQS_MAX_NUMBER_OF_MESSAGES")
			if v, err := strconv.Atoi(val); err == nil {
				return int32(v)
			}
			return 10
		}(),
		WaitTimeSeconds: func() int32 {
			val := os.Getenv("SQS_WAIT_TIME_SECONDS")
			if v, err := strconv.Atoi(val); err == nil {
				return int32(v)
			}
			return 20
		}(),
		VisibilityTimeout: func() int32 {
			val := os.Getenv("SQS_VISIBILITY_TIMEOUT")
			if v, err := strconv.Atoi(val); err == nil {
				return int32(v)
			}
			return 30
		}(),
		ReceiveBackoff: func() int {
			val := os.Getenv("SQS_RECEIVE_BACKOFF")
			if v, err := strconv.Atoi(val); err == nil {
				return v
			}
			return 1
		}(),
	}

	DynamoSettings = DynamoConfig{
		Region:          os.Getenv("AWS_REGION_NAME"),
		Endpoint:        os.Getenv("DYNAMO_ENDPOINT"),
		AccessKeyID:     os.Getenv("DYNAMO_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("DYNAMO_SECRET_ACCESS_KEY"),
		SessionToken:    os.Getenv("DYNAMO_SESSION_TOKEN"),
		TableName:       os.Getenv("DYNAMO_TABLE_NAME"),
		TTLAttribute: func() string {
			if val := os.Getenv("DYNAMO_TTL_ATTRIBUTE"); val != "" {
				return val
			}
			return "expire_at"
		}(),
		ItemExpireDays: func() int {
			val := os.Getenv("DYNAMO_ITEM_EXPIRE_DAYS")
			if v, err := strconv.Atoi(val); err == nil {
				return v
			}
			return 185
		}(),
	}
}
