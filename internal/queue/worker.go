package queue

import (
	"encoding/json"
	"fmt"

	"ai-gateway/internal/models"
	"ai-gateway/internal/services"
)

func StartWorker(workerID int) {
	fmt.Printf("Worker %d started\n", workerID)

	for {
		result, err := RedisClient.BRPop(
			Ctx,
			0,
			"jobs",
		).Result()

		if err != nil {
			fmt.Println("Worker error:", err)
			continue
		}

		jobData := result[1]

		var job models.Job

		err = json.Unmarshal([]byte(jobData), &job)
		if err != nil {
			fmt.Println("JSON decode error:", err)
			continue
		}

		fmt.Printf("Worker %d processing job\n", workerID)
		fmt.Println("Prompt:", job.Prompt)

		response, err := services.GenerateResponse(
			job.Prompt,
			job.Provider,
		)

		if err != nil {
			fmt.Println("AI processing error:", err)
			continue
		}

		fmt.Printf("Worker %d completed job\n", workerID)
		fmt.Println("Response:", response)
	}
}
