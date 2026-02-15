# TermLLM

**TermLLM** is a terminal-based interface for interacting with Large Language Models like Ollama, OpenAI, Anthropic, and more.

## Installation

```bash
git clone https://github.com/MiserableInsect/TermLLM.git
cd TermLLM
go build -o termllm
./termllm
```

## Features
- **Multi-Provider**: Support for Ollama, OpenAI, Anthropic, DeepSeek, OpenRouter.
- **TUI Interface**: Rich terminal UI with sidebar for sessions.
- **Markdown Support**: Syntax highlighting and formatted text.
- **Persistent Sessions**: Chats are saved automatically to a Vault folder.
- **Configuration**: API keys and preferences are saved permanently.

## Usage
Run the binary and follow the on-screen instructions to set up your Vault path and API keys.

Controls:
- `Tab`: Switch between Sidebar and Chat.
- `Enter`: Select item / Send message.
- `Ctrl+P`: Switch Provider.
- `Ctrl+C`: Quit.
