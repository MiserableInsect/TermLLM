package tui

import (
	"TermLLM/pkg/provider"
	"fmt"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

var (
	// Styles
	sidebarStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, true, false, false). // Right border
			Padding(0, 1)

	selectedFileStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("205")).
				Bold(true).
				Border(lipgloss.NormalBorder(), false, false, false, true). // Left border indicator
				BorderForeground(lipgloss.Color("205")).
				Padding(0, 0, 0, 1)

	fileStyle = lipgloss.NewStyle().
			Padding(0, 1)

	newChatStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")).
			Bold(true).
			Padding(0, 1)

	selectorStyle = lipgloss.NewStyle().
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62"))
)

func (m Model) View() string {
	if m.state == stateSelector {
		return m.selectorView()
	}
	if m.state == stateInput || m.state == stateSetupVault {
		return m.inputView()
	}

	// Sidebar View
	var sidebar strings.Builder
	sidebar.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63")).Render("SESSIONS") + "\n\n")

	if m.currentSession == -1 {
		sidebar.WriteString(selectedFileStyle.Render("[+] New Chat") + "\n")
	} else {
		sidebar.WriteString(newChatStyle.Render("[+] New Chat") + "\n")
	}
	sidebar.WriteString("\n")

	for i, file := range m.sessions {
		if i == m.currentSession {
			sidebar.WriteString(selectedFileStyle.Render(file) + "\n")
		} else {
			sidebar.WriteString(fileStyle.Render(file) + "\n")
		}
	}

	// Bottom Help
	sidebar.WriteString("\n\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Ctrl+P: Provider"))

	renderedSidebar := sidebarStyle.
		Width(m.sidebarWidth).
		Height(m.viewport.Height + m.textarea.Height() + 2).
		Render(sidebar.String())

	// Chat View
	chatView := strings.Join([]string{
		m.viewport.View(),
		m.textarea.View(),
	}, "\n\n")

	return lipgloss.JoinHorizontal(lipgloss.Top, renderedSidebar, chatView)
}

func (m Model) selectorView() string {
	var s strings.Builder
	s.WriteString("Select LLM Provider:\n\n")

	for i, p := range m.providers {
		cursor := " "
		if m.selectedProvider == i {
			cursor = ">"
		}
		s.WriteString(fmt.Sprintf("%s %s\n", cursor, p))
	}

	s.WriteString("\n(Press Enter to select, Esc to cancel)\n")

	return lipgloss.Place(
		m.viewport.Width+m.sidebarWidth,
		m.viewport.Height+m.textarea.Height(),
		lipgloss.Center, lipgloss.Center,
		selectorStyle.Render(s.String()),
	)
}

func (m Model) inputView() string {
	title := "Enter API Key:"
	if m.state == stateSetupVault {
		title = "Enter Path for Chat Vault (Folder):"
	}

	return lipgloss.Place(
		m.viewport.Width+m.sidebarWidth,
		m.viewport.Height+m.textarea.Height(),
		lipgloss.Center, lipgloss.Center,
		selectorStyle.Render(
			title+"\n\n"+
				m.input.View()+"\n\n"+
				"(Press Enter to confirm, Esc to cancel/quit)",
		),
	)
}

func RenderHistory(history []provider.Message, width int) string {
	// Fallback if width is zero or invalid
	if width <= 0 {
		width = 80
	}

	// Ensure reasonable content width for glamour
	// Reduce width by 10 to account for specific Glamour style margins and gutter
	contentWidth := width - 10
	if contentWidth < 20 {
		contentWidth = 20
	}

	// Initialize Glamour renderer
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(contentWidth),
	)
	if err != nil {
		return "Error initializing renderer: " + err.Error()
	}

	var b strings.Builder
	for _, msg := range history {
		role := strings.ToUpper(msg.Role)
		style := lipgloss.NewStyle().Bold(true)

		if msg.Role == "user" {
			style = style.Foreground(lipgloss.Color("205")) // Pink/Magenta
		} else {
			style = style.Foreground(lipgloss.Color("86")) // Cyan/Blue
		}

		b.WriteString(style.Render(role) + ":\n")

		// Render Markdown Content
		renderedContent, err := renderer.Render(msg.Content)
		if err != nil {
			b.WriteString(msg.Content + "\n\n")
		} else {
			b.WriteString(renderedContent)
		}

		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("---") + "\n\n")
	}
	return b.String()
}
