package middleware

import (
	"homework/internal/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

//func Logger() gin.HandlerFunc {
//	return func(c *gin.Context) {
//		start := time.Now()
//
//		c.Next()
//
//		cost := time.Since(start)
//
//		log.Printf(
//			"%s %s %d %s",
//			c.Request.Method,
//			c.Request.URL.Path,
//			c.Writer.Status(),
//			cost,
//		)
//	}
//}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		cost := time.Since(start)

		traceID, _ := c.Get(TraceIDKey)

		logger.Log.Info("http_request",
			zap.String("trace_id", traceID.(string)),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("cost", cost),
		)
	}
}
