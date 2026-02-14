package tui

import (
	"TermLLM/pkg/config"
	"TermLLM/pkg/provider"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type focusState int

const (
	focusSidebar focusState = iota
	focusChat
)

type appState int

const (
	stateChat appState = iota
	stateSelector
	stateInput      // For API Key entry
	stateSetupVault // For Vault Path entry
)

type Model struct {
	viewport      viewport.Model
	textarea      textarea.Model
	provider      provider.LLMProvider
	history       []provider.Message
	err           error
	userInput     string
	streaming     bool
	currentStream <-chan string
	providerCfg   provider.Config
	filename      string

	// Config
	appConfig config.AppConfig

	// Sidebar
	sessions       []string
	currentSession int
	focus          focusState
	sidebarWidth   int
	renamed        bool

	// Selector State
	state            appState
	providers        []string
	selectedProvider int

	// Input State (API Key or Vault Path)
	input textinput.Model
}

func InitialModel(p provider.LLMProvider, cfg provider.Config, filename string, needsSetup bool, appCfg config.AppConfig) Model {
	ta := textarea.New()
	ta.Placeholder = "Send a message..."
	ta.Focus()
	ta.Prompt = "┃ "
	ta.CharLimit = 2000
	ta.SetWidth(50)
	ta.SetHeight(3)

	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.ShowLineNumbers = false
	ta.KeyMap.InsertNewline.SetEnabled(false)

	vp := viewport.New(50, 20)
	vp.SetContent("Welcome to TermLLM!\nType a message to start chatting or /clear to reset.")

	ti := textinput.New()
	ti.Placeholder = "Enter value..."
	ti.CharLimit = 200
	ti.Width = 50

	// Initial sessions loading might fail if vault path is invalid or empty
	// We handle this in Update/Init
	sessions := []string{}
	// But let's try to load if we have a path
	if appCfg.VaultPath != "" {
		sessions, _ = ListSessions(appCfg.VaultPath)
	}

	initialState := stateChat
	if appCfg.VaultPath == "" {
		initialState = stateSetupVault
		ti.Placeholder = "Enter path to store chats (e.g., /home/user/termllm_chats)"
		ti.Focus()
	} else if needsSetup {
		initialState = stateSelector
	}

	providers := []string{
		"Ollama (Local)",
		"OpenAI",
		"Anthropic (Claude)",
		"DeepSeek",
		"OpenRouter",
	}

	return Model{
		textarea:         ta,
		viewport:         vp,
		provider:         p,
		history:          []provider.Message{},
		providerCfg:      cfg,
		filename:         filename,
		sessions:         sessions,
		currentSession:   0,
		focus:            focusChat,
		sidebarWidth:     25,
		state:            initialState,
		providers:        providers,
		selectedProvider: 0,
		renamed:          false,
		input:            ti,
		appConfig:        appCfg,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(textarea.Blink, tea.EnableMouseCellMotion)
}
