// Package server 提供 Control 的 HTTP 服务（Gin）。
package server

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// NewEngine 构建 Gin 引擎并注册路由。
// 当前只有最小接口：GET /hello 与 GET /health，后续业务接口在此扩展。
func NewEngine() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(accessLog())

	r.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hello world",
		})
	})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})
	return r
}

// accessLog 把每个请求记一行到全局 logrus（最终落到日志文件），
// 替代 gin 自带 Logger，避免两套日志格式混在一起。
func accessLog() gin.HandlerFunc {
	log := logrus.WithField("module", "server")
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.WithFields(logrus.Fields{
			"method":  c.Request.Method,
			"path":    c.Request.URL.Path,
			"status":  c.Writer.Status(),
			"latency": time.Since(start).String(),
			"client":  c.ClientIP(),
		}).Info("http request")
	}
}
