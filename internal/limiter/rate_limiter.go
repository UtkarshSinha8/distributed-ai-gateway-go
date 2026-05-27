package limiter

import (
	"fmt"
	"net/http"
	"time"

	"ai-gateway/internal/queue"

	"github.com/gin-gonic/gin"
)

const (
	RequestLimit = 5
	Window       = 60 * time.Second
)

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {

		clientIP := c.ClientIP()

		key := fmt.Sprintf("rate_limit:%s", clientIP)

		count, err := queue.RedisClient.Incr(
			queue.Ctx,
			key,
		).Result()

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Redis error",
			})
			c.Abort()
			return
		}

		if count == 1 {
			queue.RedisClient.Expire(
				queue.Ctx,
				key,
				Window,
			)
		}

		if count > RequestLimit {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
			})

			c.Abort()
			return
		}

		fmt.Printf(
			"IP %s -> Request Count: %d\n",
			clientIP,
			count,
		)

		c.Next()
	}
}
