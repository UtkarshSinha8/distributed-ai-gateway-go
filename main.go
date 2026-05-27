package main

import (
	"net/http"

	"ai-gateway/internal/handlers"
	"ai-gateway/internal/middleware"

	"ai-gateway/internal/queue"

	"ai-gateway/internal/limiter"

	"github.com/gin-gonic/gin"
)

func main() {
	queue.InitRedis()
	for i := 1; i <= 3; i++ {
		go queue.StartWorker(i)
	}
	router := gin.Default()

	router.Use(middleware.RequestLogger())
	router.Use(limiter.RateLimiter())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "AI Gateway Running",
		})
	})

	router.POST("/chat", handlers.ChatHandler)

	router.Run(":8080")
}
