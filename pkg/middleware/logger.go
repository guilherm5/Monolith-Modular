package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/logger"
	"go.uber.org/zap"
)

// Logger middleware de logging das requisições HTTP
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()
		method := c.Request.Method
		clientIP := c.ClientIP()
		userAgent := c.Request.UserAgent()

		fields := []zap.Field{
			zap.Int("status", statusCode),
			zap.String("method", method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", clientIP),
			zap.Duration("latency", latency),
			zap.String("user_agent", userAgent),
		}

		if userID, exists := c.Get("user_id"); exists {
			fields = append(fields, zap.Int64("user_id", userID.(int64)))
		}

		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("errors", c.Errors.String()))
		}

		switch {
		case statusCode >= 500:
			logger.Error("Requisição HTTP", fields...)
		case statusCode >= 400:
			logger.Warn("Requisição HTTP", fields...)
		default:
			logger.Info("Requisição HTTP", fields...)
		}
	}
}

