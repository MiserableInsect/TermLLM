package tui

import (
	"TermLLM/pkg/config"
	"TermLLM/pkg/provider"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

type errMsg error
type streamStartMsg struct {
	ch <-chan string
}
type streamChunkMsg string
type streamFinishMsg struct{}
type renameMsg string

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle States
	if m.state == stateSelector {
		return m.updateSelector(msg)
	}
	if m.state == stateInput || m.state == stateSetupVault {
		return m.updateInput(msg)
	}

	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
	)

	// Update Textarea only if focused
	if m.focus == focusChat {
		m.textarea, tiCmd = m.textarea.Update(msg)
	}
	m.viewport, vpCmd = m.viewport.Update(msg)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Calculate precise widths
		const sidebarContentWidth = 25
		const sidebarStyleWidth = 3
		totalSidebarWidth := sidebarContentWidth + sidebarStyleWidth

		availableChatWidth := msg.Width - totalSidebarWidth - 4
		if availableChatWidth < 20 {
			availableChatWidth = 20
		}

		m.sidebarWidth = sidebarContentWidth
		m.viewport.Width = availableChatWidth
		m.textarea.SetWidth(availableChatWidth)

		textareaHeight := m.textarea.Height() + 2
		m.viewport.Height = msg.Height - textareaHeight
		m.viewport.SetContent(RenderHistory(m.history, m.viewport.Width))

	case tea.MouseMsg:
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			if msg.X < m.sidebarWidth {
				m.focus = focusSidebar
				y := msg.Y
				if y == 2 {
					// New Chat (Click)
					m.startNewChat()
					return m, nil
				} else if y >= 4 {
					index := y - 4
					if index >= 0 && index < len(m.sessions) {
						m.currentSession = index
						filename := m.sessions[m.currentSession]
						fullPath := filepath.Join(m.appConfig.VaultPath, filename)
						history, err := LoadSession(fullPath)
						if err == nil {
							m.history = history
							m.viewport.SetContent(RenderHistory(m.history, m.viewport.Width))
							m.viewport.GotoBottom()
							m.filename = filename // Keep relative name for UI
							m.renamed = true
						}
					}
				}
			} else {
				m.focus = focusChat
				m.textarea.Focus()
			}
		}

	case tea.KeyMsg:
		// Global Keybindings
		if msg.String() == "ctrl+p" {
			m.state = stateSelector
			return m, nil
		}

		switch msg.Type {
		case tea.KeyTab:
			if m.focus == focusChat {
				m.focus = focusSidebar
				m.textarea.Blur()
			} else {
				m.focus = focusChat
				m.textarea.Focus()
			}
			return m, nil

		case tea.KeyUp:
			if m.focus == focusSidebar {
				if m.currentSession > -1 {
					m.currentSession--
				}
				return m, nil
			}

		case tea.KeyDown:
			if m.focus == focusSidebar {
				if m.currentSession < len(m.sessions)-1 {
					m.currentSession++
				}
				return m, nil
			}

		case tea.KeyEnter:
			if m.focus == focusSidebar {
				// New Chat (Enter)
				if m.currentSession == -1 {
					m.startNewChat()
					return m, nil
				}

				// Keep logic same as mouse for loading
				if len(m.sessions) > 0 {
					filename := m.sessions[m.currentSession]
					fullPath := filepath.Join(m.appConfig.VaultPath, filename)
					history, err := LoadSession(fullPath)
					if err == nil {
						m.history = history
						m.viewport.SetContent(RenderHistory(m.history, m.viewport.Width))
						m.viewport.GotoBottom()
						m.filename = filename
						m.renamed = true
					}
				}
				return m, nil
			}

			if m.focus == focusChat {
				if m.streaming {
					return m, nil
				}
				input := strings.TrimSpace(m.textarea.Value())
				if input == "" {
					return m, nil
				}
				m.textarea.Reset()

				if input == "/clear" {
					m.history = []provider.Message{}
					m.viewport.SetContent("Memory Cleared.")
					return m, nil
				}
				if input == "quit" {
					return m, tea.Quit
				}

				m.history = append(m.history, provider.Message{Role: "user", Content: input})

				fullPath := filepath.Join(m.appConfig.VaultPath, m.filename)
				AppendMessage(fullPath, provider.Message{Role: "user", Content: input})

				m.viewport.SetContent(RenderHistory(m.history, m.viewport.Width))
				m.viewport.GotoBottom()

				m.streaming = true
				m.history = append(m.history, provider.Message{Role: "assistant", Content: ""})

				return m, tea.Batch(tiCmd, startStreamCmd(m.provider, m.history[:len(m.history)-1]))
			}

		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		}

	case streamStartMsg:
		m.currentStream = msg.ch
		return m, readStreamParams(msg.ch)

	case streamChunkMsg:
		lastIdx := len(m.history) - 1
		if lastIdx >= 0 {
			m.history[lastIdx].Content += string(msg)
		}
		m.viewport.SetContent(RenderHistory(m.history, m.viewport.Width))
		m.viewport.GotoBottom()
		return m, readStreamParams(m.currentStream)

	case streamFinishMsg:
		m.streaming = false
		m.currentStream = nil

		lastIdx := len(m.history) - 1
		if lastIdx >= 0 {
			fullPath := filepath.Join(m.appConfig.VaultPath, m.filename)
			AppendMessage(fullPath, m.history[lastIdx])
		}

		if !m.renamed && len(m.history) >= 2 {
			fullPath := filepath.Join(m.appConfig.VaultPath, m.filename)
			return m, renameSessionCmd(m.provider, m.history, fullPath)
		}

		return m, nil

	case renameMsg:
		newFilename := string(msg) // this is full path from renameSessionCmd
		// We need relative filename for UI and m.filename
		baseName := filepath.Base(newFilename)

		if baseName != "" {
			m.filename = baseName
			m.renamed = true

			// Refresh list
			sessions, _ := ListSessions(m.appConfig.VaultPath)
			m.sessions = sessions

			for i, s := range m.sessions {
				if s == m.filename {
					m.currentSession = i
					break
				}
			}
		}
		return m, nil

	case errMsg:
		m.err = msg
		return m, nil
	}

	return m, tea.Batch(tiCmd, vpCmd)
}

func (m *Model) startNewChat() {
	m.history = []provider.Message{}
	m.renamed = false
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	m.filename = fmt.Sprintf("chat_session_%s.md", timestamp)

	// Create empty file immediately to show intention? No, wait for first message usually better.
	// But ListSessions won't show it until saved.
	// UI will show it as active though.

	if m.provider == nil {
		m.state = stateSelector
	} else {
		m.state = stateChat
		m.viewport.SetContent("New Session Started with " + m.provider.Name())
	}
}

func (m Model) updateSelector(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyUp:
			if m.selectedProvider > 0 {
				m.selectedProvider--
			}
		case tea.KeyDown:
			if m.selectedProvider < len(m.providers)-1 {
				m.selectedProvider++
			}
		case tea.KeyEnter:
			selection := m.providers[m.selectedProvider]
			provKey := "ollama"
			if strings.Contains(selection, "OpenAI") {
				provKey = "openai"
			}
			if strings.Contains(selection, "Anthropic") {
				provKey = "anthropic"
			}
			if strings.Contains(selection, "DeepSeek") {
				provKey = "deepseek"
			}
			if strings.Contains(selection, "OpenRouter") {
				provKey = "openrouter"
			}

			// Check AppConfig first
			apiKey := m.appConfig.APIKeys[provKey]

			// Then Env
			if apiKey == "" {
				apiKey = os.Getenv(strings.ToUpper(provKey) + "_API_KEY")
			}

			// If missing and not Ollama, prompt
			if apiKey == "" && provKey != "ollama" {
				m.state = stateInput
				m.input.Reset()
				m.input.Placeholder = "Enter API Key for " + selection
				m.input.Focus()
				return m, textarea.Blink
			}

			return m.initProvider(provKey, apiKey)

		case tea.KeyEsc:
			if len(m.history) > 0 {
				m.state = stateChat
			} else {
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m Model) updateInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			value := strings.TrimSpace(m.input.Value())

			if m.state == stateSetupVault {
				if value == "" {
					return m, nil // Require path
				}
				// Create dir
				if err := os.MkdirAll(value, 0755); err != nil {
					m.input.Placeholder = "Error creating dir: " + err.Error()
					m.input.SetValue("")
					return m, nil
				}

				// Save Config
				m.appConfig.VaultPath = value
				config.SaveConfig(&m.appConfig)

				// Reload sessions
				sessions, _ := ListSessions(value)
				m.sessions = sessions

				// Move to Selector
				m.state = stateSelector
				return m, nil
			}

			if m.state == stateInput {
				// API Key Entry
				apiKey := value
				selection := m.providers[m.selectedProvider]
				provKey := "ollama"
				if strings.Contains(selection, "OpenAI") {
					provKey = "openai"
				}
				if strings.Contains(selection, "Anthropic") {
					provKey = "anthropic"
				}
				if strings.Contains(selection, "DeepSeek") {
					provKey = "deepseek"
				}
				if strings.Contains(selection, "OpenRouter") {
					provKey = "openrouter"
				}

				// Save Key
				m.appConfig.APIKeys[provKey] = apiKey
				config.SaveConfig(&m.appConfig)

				return m.initProvider(provKey, apiKey)
			}

		case tea.KeyEsc:
			if m.state == stateSetupVault {
				return m, tea.Quit // Can't proceed without Vault
			}
			m.state = stateSelector
			return m, nil
		}
	}
	return m, cmd
}

func (m Model) initProvider(provKey, apiKey string) (Model, tea.Cmd) {
	cfg := provider.Config{
		APIKey: apiKey,
	}

	switch provKey {
	case "ollama":
		cfg.Model = "deepseek-r1:1.5b"
	case "openai":
		cfg.Model = "gpt-4o"
	case "anthropic":
		cfg.Model = "claude-3-5-sonnet-20240620"
	case "deepseek":
		cfg.Model = "deepseek-chat"
		cfg.BaseURL = "https://api.deepseek.com/chat/completions"
	case "openrouter":
		cfg.Model = "openai/gpt-4o"
		cfg.BaseURL = "https://openrouter.ai/api/v1/chat/completions"
	}

	var p provider.LLMProvider
	switch provKey {
	case "ollama":
		p = provider.NewOllamaProvider(cfg)
	case "openai", "deepseek", "openrouter":
		p = provider.NewOpenAIProvider(cfg)
	case "anthropic":
		p = provider.NewAnthropicProvider(cfg)
	}

	m.provider = p
	m.startNewChat()

	return m, nil
}

func startStreamCmd(p provider.LLMProvider, history []provider.Message) tea.Cmd {
	return func() tea.Msg {
		ch, err := p.Stream(history)
		if err != nil {
			return errMsg(err)
		}
		return streamStartMsg{ch: ch}
	}
}

func readStreamParams(ch <-chan string) tea.Cmd {
	return func() tea.Msg {
		if ch == nil {
			return streamFinishMsg{}
		}
		content, ok := <-ch
		if !ok {
			return streamFinishMsg{}
		}
		return streamChunkMsg(content)
	}
}

func renameSessionCmd(p provider.LLMProvider, history []provider.Message, currentFullPath string) tea.Cmd {
	return func() tea.Msg {
		if len(history) == 0 {
			return nil
		}
		title, err := p.GenerateTitle(history[0].Content)
		if err != nil || title == "" {
			return nil
		}

		safeTitle := sanitizeFilename(title)
		newFilename := safeTitle + ".md"
		dir := filepath.Dir(currentFullPath)
		newFullPath := filepath.Join(dir, newFilename)

		if newFullPath == currentFullPath {
			return nil
		}

		if err := os.Rename(currentFullPath, newFullPath); err != nil {
			return nil
		}

		return renameMsg(newFullPath)
	}
}

func sanitizeFilename(name string) string {
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "/", "-")
	name = strings.ReplaceAll(name, "\"", "")
	name = strings.ReplaceAll(name, "'", "")
	return name
}
