package ui

import (
	"TermLLM/pkg/provider"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func SelectProvider() (string, provider.Config) {
	reader := bufio.NewReader(os.Stdin)
	var config provider.Config

	fmt.Println("Select Provider:")
	fmt.Println("1. Ollama (Local)")
	fmt.Println("2. OpenAI")
	fmt.Println("3. Anthropic (Claude)")
	fmt.Println("4. DeepSeek")
	fmt.Println("5. OpenRouter")
	fmt.Print("Enter choice (1-5): ")

	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)

	var providerName string

	switch choice {
	case "1":
		providerName = "ollama"
		fmt.Print("Enter Model Name (default: deepseek-r1:1.5b): ")
	case "2":
		providerName = "openai"
		fmt.Print("Enter Model Name (default: gpt-4o): ")
	case "3":
		providerName = "anthropic"
		fmt.Print("Enter Model Name (default: claude-3-5-sonnet-20240620): ")
	case "4":
		providerName = "deepseek"
		fmt.Print("Enter Model Name (default: deepseek-chat): ")
	case "5":
		providerName = "openrouter"
		fmt.Print("Enter Model Name (default: openai/gpt-4o): ")
	default:
		fmt.Println("Invalid choice, defaulting to Ollama")
		providerName = "ollama"
	}

	model, _ := reader.ReadString('\n')
	config.Model = strings.TrimSpace(model)

	if config.Model == "" {
		switch providerName {
		case "ollama":
			config.Model = "deepseek-r1:1.5b"
		case "openai":
			config.Model = "gpt-4o"
		case "anthropic":
			config.Model = "claude-3-5-sonnet-20240620"
		case "deepseek":
			config.Model = "deepseek-chat"
		case "openrouter":
			config.Model = "openai/gpt-4o"
		}
	}

	// If API Key is needed and not in Env, ask for it?
	// For simplicity, we assume Env vars are set, or user can input it.
	// Let's check env vars and prompt if missing for non-local.
	if providerName != "ollama" {
		envKey := ""
		switch providerName {
		case "openai":
			envKey = "OPENAI_API_KEY"
		case "anthropic":
			envKey = "ANTHROPIC_API_KEY"
		case "deepseek":
			envKey = "DEEPSEEK_API_KEY"
		case "openrouter":
			envKey = "OPENROUTER_API_KEY"
		}

		if os.Getenv(envKey) == "" {
			fmt.Printf("API Key (%s) not found in env. Enter API Key: ", envKey)
			key, _ := reader.ReadString('\n')
			config.APIKey = strings.TrimSpace(key)
		}
	}

	return providerName, config
}
