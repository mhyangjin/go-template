# go-template

AWS 리소스(DynamoDB / SQS / Kinesis)와 외부 HTTP API를 사용하는 Go 워커 + HTTP 서버
템플릿입니다. 도메인 로직은 비어 있고, 각 인터페이스의 사용법을 보여주는 `Example*`
구현만 들어 있습니다.

## 구성

```
main.go                          배선: 설정 → 로거 → HTTP 서버 → AWS 클라이언트 → SQS 컨슈머 → graceful shutdown
configs/config.go                .env / 환경변수 로딩 (전역 *Settings 변수)
logger/logger.go                 logrus JSON 로거 + gin 미들웨어
router/router.go                 gin 라우터, /system 헬스체크
internal/dynamodb/
  client.go                      InitDynamo / GetDynamo / CloseIdle (싱글턴)
  repository.go                  Repository 인터페이스 + DynamoRepository 구현
  transaction.go                 TransactWriteItems 빌더 (Put / Delete / Update / Commit)
  expression.go                  Transaction.UpdateWithExpression
  attributevalue.go              MarshalWithTTL / MarshalWithDefaultTTL / TTLFromNow
  model.go                       DynamoUpdateItem 인터페이스 + ExampleItem
internal/sqs/
  consumer.go                    Handler 인터페이스 + 워커풀 Consumer
  handler.go                     ExampleHandler (Handler 구현 예시)
  sqs_provider.go                Provider (Receive / Delete / ChangeVisibility / Send)
  factory.go                     큐 URL별 Provider 생성
internal/kinesis/
  client.go                      Client 래퍼
  publisher.go                   Publisher (EventEnvelope 래핑 발행 + PublishRaw)
internal/httpclient/
  client.go                      커넥션 풀 튜닝된 *http.Client 래퍼
  http_provider.go               Provider (Get / Post, 지수 백오프 재시도, HTTPError)
  example_provider.go            ExampleProvider (외부 API별 래퍼 예시)
util/                            base64, AttributeValue 정리, KST/UTC 시간 헬퍼
```

## 시작하기

```bash
cp .env.example .env     # 값 채우기
go mod tidy
go run .
curl localhost:8080/system
```

`SQS_QUEUE_NAME`이 비어 있으면 컨슈머 없이 HTTP 서버만 기동하므로, AWS 리소스 없이도
바로 실행해볼 수 있습니다.

## 새 서비스로 만들기

1. **모듈명 변경** — `go.mod`의 `module go-template`을 바꾸고 임포트 경로를 일괄 치환:
   ```bash
   go mod edit -module github.com/your-org/your-service
   grep -rl '"go-template/' --include="*.go" . | xargs sed -i '' 's|"go-template/|"github.com/your-org/your-service/|g'
   ```
2. **SQS 핸들러 구현** — `internal/sqs/handler.go`의 `ExampleHandler`를 도메인 핸들러로
   교체합니다. `Handle`이 `nil`을 반환하면 메시지가 삭제되고, `error`를 반환하면 삭제하지
   않아 visibility timeout 이후 재처리됩니다.
3. **DynamoDB 아이템 정의** — `internal/dynamodb/model.go`의 `ExampleItem`을 참고해
   `DynamoUpdateItem`(`TableName` / `Key` / `UpdateExpression`)을 구현하면
   `Transaction.Update`로 트랜잭션 갱신이 가능합니다.
4. **외부 API provider 추가** — `internal/httpclient/example_provider.go`를 복사해
   외부 시스템별로 헤더/경로/DTO를 캡슐화합니다.
5. **Dockerfile 라벨/이미지명**을 서비스에 맞게 수정합니다.

## 인터페이스 사용법

### DynamoDB

```go
repo := db.NewRepository(db.GetDynamo())

// 단건 저장 / 조회 / 삭제
err := repo.PutItem(ctx, table, item)
err = repo.GetItem(ctx, table, "PK", "MY#1", &out)
err = repo.DeleteItem(ctx, table, "PK", "MY#1")

// 인덱스 조회 (indexName이 ""이면 기본 테이블)
err = repo.QueryByIndex(ctx, table, "GSI_NAME", "PK", "MY#1", &list)

// 트랜잭션 (DynamoUpdateItem 구현체 사용)
tx := repo.NewTransaction()
_ = tx.Update(&db.ExampleItem{PK: "MY#1", SK: "STATUS", Status: "DONE"})
err = tx.Commit(ctx)

// TTL 속성을 주입해 마샬링
av, err := db.MarshalWithDefaultTTL(item)   // configs의 TTL 속성명 / 만료일수 사용
```

### SQS

```go
consumer := sqs.NewConsumer(
    sqsClient, queueURL,
    workerCount, maxNumberOfMessages, waitTimeSeconds, visibilityTimeout,
    receiveBackoff, handler,   // handler는 sqs.Handler 구현체
)
go consumer.Run(ctx)   // ctx 취소 시 워커가 모두 종료된 뒤 반환

// 메시지 발행 등 직접 제어가 필요하면 Provider 사용
p := sqs.NewFactory(sqsClient).Provider(queueURL)
msgID, err := p.SendMessage(ctx, body, 0, map[string]string{"key": "value"})
```

### Kinesis

```go
publisher := kinesis.NewPublisher(streamName, kinesisClient)

// EventEnvelope{event_type, occurred_at, version, data}로 감싸서 발행
err := publisher.Publish(ctx, partitionKey, "MY_EVENT", "V1", payload)

// 래핑 없이 원본 바이트 발행
err = publisher.PublishRaw(ctx, partitionKey, data)

publisher.Close()   // 종료 후 Publish는 에러 반환
```

### HTTP 클라이언트

```go
client := httpclient.NewClient(timeout, maxConnections)
provider := httpclient.NewProvider(client, baseURL)

// Post는 5xx / 429 / 네트워크 오류에 대해 지수 백오프로 최대 3회 재시도
err := provider.Post(ctx, "/api/path", headers, req, &resp)
err = provider.Get(ctx, "/api/path", headers, &resp)
```

## 환경 변수

전체 목록과 기본값은 [`.env.example`](.env.example)을 참고하세요. 주요 항목:

| 변수 | 설명 |
|---|---|
| `ADDR` / `PORT` | HTTP 서버 바인딩 주소 |
| `LOG_LEVEL` | logrus 레벨 (debug/info/warn/error) |
| `AWS_REGION_NAME` | DynamoDB 클라이언트 리전 |
| `DYNAMO_ENDPOINT` | 로컬 DynamoDB 엔드포인트 (비우면 실제 AWS) |
| `DYNAMO_TABLE_NAME` | 기본 테이블명 (`ExampleItem.TableName`이 사용) |
| `DYNAMO_TTL_ATTRIBUTE` / `DYNAMO_ITEM_EXPIRE_DAYS` | TTL 속성명과 만료 일수 |
| `SQS_QUEUE_NAME` | 비우면 컨슈머 미실행 |
| `KINESIS_STREAM_NAME` | 발행 대상 스트림 |
| `HTTP_BASE_URL` / `HTTP_API_KEY` | `ExampleProvider`가 호출할 외부 API |

DynamoDB credential 환경변수(`DYNAMO_ACCESS_KEY_ID` 등)를 비워두면 기본 credential
chain(IAM role, `~/.aws/credentials`)을 사용합니다. SQS/Kinesis 클라이언트는 항상
`config.LoadDefaultConfig`의 기본 chain을 사용합니다.

## Docker

```bash
docker build -t go-template .
docker run --rm -p 8080:8080 --env-file .env go-template
```

DataDog 자동 트레이싱(orchestrion)이 필요하면 `Dockerfile`의 해당 주석 블록을 해제하고
기본 `go build` 라인을 주석 처리하세요.

## 작성자

문의 / 제안: julu1@naver.com

## 라이센스

MIT License

```
Copyright (c) 2026 julu1

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
