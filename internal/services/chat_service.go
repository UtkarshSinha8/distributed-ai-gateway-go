package services

import (
	"ai-gateway/internal/providers"
	"errors"
)

func GetProvider(providerName string) (providers.AIProvider, error) {
	switch providerName {

	case "openai":
		return providers.OpenAIProvider{}, nil

	case "gemini":
		return providers.GeminiProvider{}, nil

	default:
		return nil, errors.New("invalid provider")
	}
}

func GenerateResponse(prompt string, providerName string) (string, error) {
	provider, err := GetProvider(providerName)
	if err != nil {
		return "", err
	}

	response, err := provider.Generate(prompt)
	if err != nil {
		return "", err
	}

	return response, nil
}
