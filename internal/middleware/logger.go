package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		fmt.Println("Request started")

		c.Next()

		duration := time.Since(start)

		fmt.Println("Request completed")
		fmt.Println("Path:", c.Request.URL.Path)
		fmt.Println("Method:", c.Request.Method)
		fmt.Println("Status:", c.Writer.Status())
		fmt.Println("Duration:", duration)
	}
}
