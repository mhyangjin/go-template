# syntax=docker/dockerfile:1.7
FROM --platform=$BUILDPLATFORM golang:1.24.4-bullseye AS builder

ARG TARGETOS
ARG TARGETARCH
ENV CGO_ENABLED=0

WORKDIR /app

RUN apt-get update && apt-get install -y ca-certificates
COPY go.mod go.sum ./
RUN go mod download

# 소스 복사
COPY . .

RUN mkdir -p /out

# --- 선택: DataDog 자동 트레이싱 (필요 시 아래 4줄 주석 해제 후 기본 빌드 주석 처리) ---
# RUN go install github.com/DataDog/orchestrion@v1.8.0
# RUN go get github.com/DataDog/dd-trace-go/orchestrion/all/v2@v2.6.0
# RUN orchestrion pin
# RUN GOOS=$TARGETOS GOARCH=$TARGETARCH orchestrion go build -buildvcs=false -ldflags="-s -w" -o /out/app .

RUN GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -buildvcs=false -ldflags="-s -w" -o /out/app .

# ------------------------------------------------------
FROM debian:bullseye-slim AS final

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Go 바이너리
COPY --from=builder /out/app .

ARG VERSION=local
ARG REPOSITORY_GIT_BRANCH=unknown

ENTRYPOINT ["/app/app"]

LABEL version=${VERSION} \
      repository.git.branch=${REPOSITORY_GIT_BRANCH} \
      target.image=go-template
