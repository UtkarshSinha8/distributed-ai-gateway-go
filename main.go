package main

import (
	"net/http"

	"ai-gateway/internal/handlers"
	"ai-gateway/internal/middleware"

	"ai-gateway/internal/queue"

	"ai-gateway/internal/limiter"

	"ai-gateway/internal/metrics"
	"context"

	"log"

	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		panic("Error loading .env")
	}
	metrics.RegisterMetrics()
	queue.InitRedis()
	for i := 1; i <= 3; i++ {
		go queue.StartWorker(i)
	}
	router := gin.Default()

	router.Use(middleware.RequestLogger())
	router.Use(limiter.RateLimiter())
	router.Use(middleware.PrometheusMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "AI Gateway Running",
		})
	})

	router.POST("/chat", handlers.ChatHandler)
	router.GET("/stream", handlers.StreamHandler)
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		err := srv.ListenAndServe()

		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()
	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-quit

	log.Println("Shutdown signal received")
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	err = srv.Shutdown(ctx)

	if err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited gracefully")
}
