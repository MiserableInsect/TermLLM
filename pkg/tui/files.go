package tui

import (
	"TermLLM/pkg/provider"
	"fmt"
	"os"
	"sort"
	"strings"
)

// ListSessions returns a list of markdown files in the vaultDir, sorted by modification time (newest first).
func ListSessions(vaultDir string) ([]string, error) {
	entries, err := os.ReadDir(vaultDir)
	if err != nil {
		return []string{}, err
	}

	type fileInfo struct {
		Name    string
		ModTime int64
	}
	var files []fileInfo

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			info, err := entry.Info()
			if err == nil {
				files = append(files, fileInfo{
					Name:    entry.Name(),
					ModTime: info.ModTime().Unix(),
				})
			}
		}
	}

	// Sort newest first
	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime > files[j].ModTime
	})

	var filenames []string
	for _, f := range files {
		filenames = append(filenames, f.Name)
	}

	return filenames, nil
}

// LoadSession reads a markdown file and parses it into history.
// Very basic parsing: identifying roles by "ROLE:" prefix or similar.
// Since we save in a specific format in view.go/RenderHistory, we should try to parse that back.
// Or effectively, we just append to the file and read raw text?
// The current implementation in Main.go was likely simple.
// Let's implement a parser compatible with our RenderHistory output if possible,
// OR just store valid JSON lines in a separate file?
// The user wants .md files. Parsing markdown back to structured messages is hard.
// Strategy: content is appended to the file.
// We can reconstruct history by reading the file.
// For now, let's assume we just load the file content and maybe last few context?
// Actually, `provider.Message` history is needed for context.
// If we only have the MD file, we might lose strict role separation if we don't parse carefully.
// Let's implement a simple parser that looks for "USER:" and "ASSISTANT:" markers.
func LoadSession(path string) ([]provider.Message, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Basic parsing strategy:
	// Split by "---" separator we use in RenderHistory.
	// Then look for "USER:" or "ASSISTANT:" etc.

	blocks := strings.Split(string(content), "\n\n---\n\n")
	var history []provider.Message

	for _, block := range blocks {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}

		// Check for prefixes (Markdown might have bold **ROLE**)
		// Our RenderHistory uses: style.Render(role) + ":\n"
		// which usually results in "USER:\n" or "**USER**:\n" depending on lipgloss renderer in file?
		// Actually, lipgloss renders ANSI codes which are stripped in text editors usually,
		// BUT we are writing to file.
		// Wait, `AppendMessage` writes cleanly?
		// We need to ensure `AppendMessage` writes in a format we can read.
		// Let's check AppendMessage implementation.

		// Assuming AppendMessage writes:
		// USER:
		// content...
		//
		// ---

		lines := strings.SplitN(block, "\n", 2)
		if len(lines) < 2 {
			continue
		}

		roleLine := strings.ToUpper(strings.TrimSpace(lines[0]))
		content := strings.TrimSpace(lines[1])

		role := "user"
		if strings.Contains(roleLine, "ASSISTANT") || strings.Contains(roleLine, "AI") {
			role = "assistant"
		} else if strings.Contains(roleLine, "SYSTEM") {
			role = "system"
		}

		history = append(history, provider.Message{Role: role, Content: content})
	}

	return history, nil
}

// AppendMessage appends a message to the file in a format readable by LoadSession.
func AppendMessage(path string, msg provider.Message) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	// Format:
	// ROLE:
	// Content
	//
	// ---
	//

	role := strings.ToUpper(msg.Role)
	entry := fmt.Sprintf("%s:\n%s\n\n---\n\n", role, msg.Content)

	if _, err := f.WriteString(entry); err != nil {
		return err
	}
	return nil
}
