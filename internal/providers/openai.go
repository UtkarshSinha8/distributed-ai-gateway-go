package providers

import (
	"fmt"
	"time"
)

type OpenAIProvider struct {
}

func (o OpenAIProvider) Generate(prompt string) (string, error) {
	fmt.Println("OpenAI processing started:", prompt)

	time.Sleep(5 * time.Second)

	fmt.Println("OpenAI processing completed:", prompt)

	return "OpenAI Response: " + prompt, nil
}
