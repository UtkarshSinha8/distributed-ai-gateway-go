package providers

type AIProvider interface {
	Generate(prompt string) (string, error)
}
