package handlers

import (
	"net/http"

	"ai-gateway/internal/models"
	"ai-gateway/internal/queue"

	"github.com/gin-gonic/gin"
)

func ChatHandler(c *gin.Context) {
	var req models.ChatRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON",
		})
		return
	}

	providerName := c.DefaultQuery("provider", "openai")

	job := models.Job{
		Prompt:   req.Prompt,
		Provider: providerName,
	}

	err = queue.PushJob(job)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to push job",
		})
		return
	}

	aiResponse := "Job added to queue"

	response := models.ChatResponse{
		Message: aiResponse,
	}

	c.JSON(http.StatusOK, response)
}
