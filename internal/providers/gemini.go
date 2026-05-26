package providers

type GeminiProvider struct {
}

func (g GeminiProvider) Generate(prompt string) (string, error) {
	return "Gemini Response: " + prompt, nil
}
