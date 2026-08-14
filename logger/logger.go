package logger

import (
	"go-template/configs"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// SetupLogger sets Gin's default writer to use logrus with JSON formatting.
func SetupLogger() {
	// Set logrus to JSON format
	logrus.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyMsg: "message", // 기본 "msg" → "message"
		},
	})
	logrus.SetOutput(os.Stdout)
	level, err := logrus.ParseLevel(configs.AppSettings.LogLevel)
	if err != nil {
		logrus.SetLevel(logrus.InfoLevel) // 기본값으로 Info 레벨 설정
	} else {
		logrus.SetLevel(level)
	}
	// Package-level logger used by logger
	appLog.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyMsg: "message", // 기본 "msg" → "message"
		},
	})
	appLog.SetOutput(os.Stdout)
	appLog.SetLevel(level)

	// Set Gin to use logrus logger for logging
	gin.DefaultWriter = appLog.Out
}

// 커스텀 logrus 기반 미들웨어
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// 🔕 health check 로그 제외
		if path == "/system" {
			c.Next()
			return
		}

		logrus.WithFields(logrus.Fields{
			"status":   c.Writer.Status(),
			"method":   c.Request.Method,
			"path":     c.Request.URL.Path,
			"clientIP": c.ClientIP(),
			"latency":  c.Writer.Header().Get("X-Response-Time"),
		}).Info("Request handled")
	}
}

var appLog = logrus.New()

func GetLogger() *logrus.Logger {
	return appLog
}

func Info(args ...interface{}) {
	appLog.Info(args...)
}

func Debug(args ...interface{}) {
	appLog.Debug(args...)
}

func Error(args ...interface{}) {
	appLog.Error(args...)
}

func Fatal(args ...interface{}) {
	appLog.Fatal(args...)
}

func Infof(format string, args ...interface{}) {
	appLog.Infof(format, args...)
}

func Debugf(format string, args ...interface{}) {
	appLog.Debugf(format, args...)
}

func Errorf(format string, args ...interface{}) {
	appLog.Errorf(format, args...)
}

func Fatalf(format string, args ...interface{}) {
	appLog.Fatalf(format, args...)
}
