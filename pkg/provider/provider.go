package provider

// Message represents a single message in the conversation history.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// LLMProvider defines the interface for interacting with different LLM APIs.
type LLMProvider interface {
	// Stream sends a chat history and returns a channel that streams the response chunks.
	// It returns an error if the request fails to start.
	Stream(history []Message) (<-chan string, error)

	// GenerateTitle generates a short title (3-5 words) based on the given prompt.
	GenerateTitle(prompt string) (string, error)

	// Name returns the name of the provider (e.g., "Ollama", "OpenAI").
	Name() string
}

// Config holds the configuration for a provider.
type Config struct {
	APIKey  string
	BaseURL string
	Model   string
}
