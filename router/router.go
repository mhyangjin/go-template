package router

import (
	"github.com/gin-gonic/gin"
	"go-template/logger"
	"net/http"
	"time"
)

func SetupRouter() *gin.Engine {
	r := gin.New() // 기본 Logger 미들웨어 사용 안함
	r.Use(gin.Recovery())
	r.Use(logger.LoggerMiddleware())
	r.GET("/system", func(c *gin.Context) {
		//logger.Info("Health check ping")
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	})
	return r
}
