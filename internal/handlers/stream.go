package handlers

import (
	"ai-gateway/internal/services"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func StreamHandler(c *gin.Context) {

	prompt := c.Query("prompt")

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")

	flusher, ok := c.Writer.(http.Flusher)

	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Streaming unsupported",
		})
		return
	}

	words, err := services.GenerateStreamingResponse(prompt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	for _, word := range words {

		fmt.Fprintf(c.Writer, "data: %s\n\n", word)

		flusher.Flush()

		time.Sleep(200 * time.Millisecond)
	}
	fmt.Fprintf(c.Writer, "data: [DONE]\n\n")
	flusher.Flush()
}
