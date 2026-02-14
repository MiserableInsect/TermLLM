package main

import (
	"TermLLM/pkg/config"
	"TermLLM/pkg/provider"
	"TermLLM/pkg/tui"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Default Configuration
const (
	DefaultProvider = "ollama"
	DefaultModel    = "deepseek-r1:1.5b"
	ExitCommand     = "quit"
	BotName         = "🤖 AI"
	UserName        = "👤 You"
)

func main() {
	// 1. Parse Flags
	providerFlag := flag.String("provider", "", "LLM Provider (ollama, openai, etc.)")
	modelFlag := flag.String("model", "", "Model Name (e.g. gpt-4, llama3)")
	apiKeyFlag := flag.String("key", "", "API Key")
	nameFlag := flag.String("name", "", "Session Name")
	flag.Parse()

	// 1.5 Load App Config
	appCfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Warning: Could not load config: %v\n", err)
		appCfg = &config.AppConfig{}
	}

	var providerName string
	var cfg provider.Config
	var llmClient provider.LLMProvider
	// var err error // Already declared above

	// 2. Setup Logic
	var needsSetup bool
	// If input is empty/default, we trigger setup in TUI
	if *providerFlag == "" {
		needsSetup = true
		// We can set default config placeholders if needed
		// Initialize llmClient and config to default/empty values if setup is needed
		// The TUI will handle the actual selection and initialization.
		// For now, we can pass nil or a default empty provider.
		// Let's pass a dummy config and nil client, TUI will override.
		llmClient = nil // Will be initialized in TUI
		cfg = provider.Config{}
	} else {
		providerName = *providerFlag
		cfg = resolveConfig(*providerFlag, *modelFlag, *apiKeyFlag)
		// Override with AppConfig API Key if missing
		if cfg.APIKey == "" {
			if key, ok := appCfg.APIKeys[providerName]; ok {
				cfg.APIKey = key
			}
		}

		llmClient, err = createProvider(providerName, cfg)
		if err != nil {
			fmt.Printf("Error initializing provider: %v\n", err)
			return
		}
	}

	// 3. Setup Initial Filename
	var filename string
	if *nameFlag != "" {
		filename = *nameFlag + ".md"
	} else {
		timestamp := time.Now().Format("2006-01-02_15-04-05")
		filename = fmt.Sprintf("chat_session_%s.md", timestamp)
	}

	// 4. Start TUI Program
	p := tea.NewProgram(tui.InitialModel(llmClient, cfg, filename, needsSetup, *appCfg), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}

func sanitizeFilename(name string) string {
	// Remove quotes and invalid characters
	name = strings.ReplaceAll(name, "\"", "")
	name = strings.ReplaceAll(name, "'", "")
	reg, _ := regexp.Compile("[^a-zA-Z0-9-_]+")
	safe := reg.ReplaceAllString(name, "_")
	return strings.Trim(safe, "_")
}

func resolveConfig(prov, model, key string) provider.Config {
	cfg := provider.Config{
		APIKey: key,
		Model:  model,
	}

	// Load API Key from Env if not provided
	if cfg.APIKey == "" {
		switch prov {
		case "openai", "deepseek", "openrouter":
			cfg.APIKey = os.Getenv("OPENAI_API_KEY")
			if prov == "deepseek" && cfg.APIKey == "" {
				cfg.APIKey = os.Getenv("DEEPSEEK_API_KEY")
			}
			if prov == "openrouter" && cfg.APIKey == "" {
				cfg.APIKey = os.Getenv("OPENROUTER_API_KEY")
			}
		case "anthropic":
			cfg.APIKey = os.Getenv("ANTHROPIC_API_KEY")
		}
	}

	// Set Default Models if not provided
	if cfg.Model == "" {
		switch prov {
		case "ollama":
			cfg.Model = DefaultModel
		case "openai":
			cfg.Model = "gpt-4o"
		case "anthropic":
			cfg.Model = "claude-3-5-sonnet-20240620"
		case "deepseek":
			cfg.Model = "deepseek-chat"
		case "openrouter":
			cfg.Model = "openai/gpt-4o"
		}
	}

	return cfg
}

func createProvider(name string, cfg provider.Config) (provider.LLMProvider, error) {
	switch name {
	case "ollama":
		return provider.NewOllamaProvider(cfg), nil
	case "openai":
		return provider.NewOpenAIProvider(cfg), nil
	case "deepseek":
		cfg.BaseURL = "https://api.deepseek.com/chat/completions"
		return provider.NewOpenAIProvider(cfg), nil
	case "openrouter":
		cfg.BaseURL = "https://openrouter.ai/api/v1/chat/completions"
		return provider.NewOpenAIProvider(cfg), nil
	case "anthropic":
		return provider.NewAnthropicProvider(cfg), nil
	default:
		return nil, fmt.Errorf("unknown provider: %s", name)
	}
}
