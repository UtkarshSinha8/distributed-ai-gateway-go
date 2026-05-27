package services

import (
	"ai-gateway/internal/providers"
	"strings"
)

func GenerateStreamingResponse(prompt string) ([]string, error) {

	openaiProvider := providers.OpenAIProvider{}

	response, err := openaiProvider.Generate(prompt)

	if err != nil {
		return nil, err
	}

	words := strings.Split(response, " ")

	return words, nil
}
