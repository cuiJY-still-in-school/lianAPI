# lianAPI

**AI-Friendly Unified API Gateway**

lianAPI is a unified API gateway tool that packages user APIs for AI agents like OpenClaw and OpenCode. It provides a CLI interface for managing API providers, running a local API server, and creating custom API plugins.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Features

- **Unified API Gateway** - Single endpoint to access 70+ API providers
- **CLI with TUI** - Interactive configuration with colored output
- **Plugin System** - Create and publish your own API services
- **Multi-Platform** - Runs on Linux and macOS
- **AI Integration** - Connect to OpenClaw and OpenCode via MCP

## Supported Providers

### AI & ML
- OpenAI, Claude, DeepSeek, Groq, Mistral, Cohere
- Hugging Face, Fireworks AI, TogetherAI, Perplexity
- NVIDIA NIM, Cerebras, Cloudflare Workers AI
- Local: Ollama, LM Studio

### Cloud & DevOps
- AWS, Azure, Alibaba Cloud, Google Cloud
- DigitalOcean, Cloudflare, Vercel, Render
- MongoDB, Firebase, Supabase

### Email
- SendGrid, Resend, Mailgun, Postmark
- Amazon SES, Mailchimp, Office365, Sendinblue
- SMTP2GO, SparkPost

### Social & IM
- Slack, Discord, Telegram, Notion, Twitter
- DingTalk, Feishu (Lark), WeChat Work

### Maps & Location
- Amap (高德地图), Baidu Maps, Google Maps

### Payments
- Stripe

## Installation

### Quick Install (Linux/macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/cuiJY-still-in-school/lianAPI/main/install.sh | bash
```

### Install with Options

```bash
# Install to custom directory
curl -fsSL https://raw.githubusercontent.com/cuiJY-still-in-school/lianAPI/main/install.sh | bash -s -- --install-dir /usr/local/bin

# Install and connect to OpenClaw
curl -fsSL https://raw.githubusercontent.com/cuiJY-still-in-school/lianAPI/main/install.sh | bash -s -- --connect-openclaw

# Install and connect to OpenCode
curl -fsSL https://raw.githubusercontent.com/cuiJY-still-in-school/lianAPI/main/install.sh | bash -s -- --connect-opencode
```

### Manual Install

1. Download the latest binary for your platform from [Releases](https://github.com/cuiJY-still-in-school/lianAPI/releases)
2. Make it executable: `chmod +x lian`
3. Move to PATH: `mv lian ~/.local/bin/`
4. Add to PATH if needed

## Usage

### CLI Commands

```bash
# Show help
lian --help

# Configure a provider (interactive TUI)
lian configure

# Start the API server (port 1437)
lian start

# List configured providers
lian list

# Search providers
lian search <keyword>
lian search github
lian search email
lian search gpt

# Generate API documentation
lian docs

# Connect to AI platforms
lian connect openclaw   # Connect to OpenClaw
lian connect opencode    # Connect to OpenCode
```

### Plugin System

```bash
# List installed plugins
lian plugin list

# Create a new plugin
lian plugin create my-api "My custom API"

# Install plugin from directory
lian plugin install ./my-plugin

# Remove plugin
lian plugin remove my-api

# Show plugin info
lian plugin info my-api
```

### API Server Endpoints

Once running (`lian start`), the server provides:

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/call` | POST | Call an API |
| `/discover` | GET | Discover available APIs |
| `/providers` | GET | List configured providers |
| `/health` | GET | Health check |

### API Request Format

```bash
curl -X POST http://localhost:1437/api/call \
  -H "Content-Type: application/json" \
  -d '{
    "provider": "openai",
    "api": "ChatCompletions",
    "body": {
      "model": "gpt-4o-mini",
      "messages": [{"role": "user", "content": "Hello"}]
    }
  }'
```

## Configuration

Config is stored at `~/.lian/config.json`

```json
{
  "port": 1437,
  "providers": []
}
```

Provider API keys can be set via environment variables or in the config file.

## Plugin Development

Create and share your own plugins! See the [Plugin Development Guide](docs/PLUGIN_DEVELOPMENT.md) for full documentation.

```bash
# Create a new plugin
lian plugin create my-api "My custom API"

# Install from directory
lian plugin install ./my-plugin
```

### Plugin Structure

```
~/.lian/plugins/<name>/
├── plugin.json      # Plugin manifest
├── handler.py       # Handler script (Python/JS/Shell/Go)
└── requirements.txt # Optional dependencies
```

### Quick Example

```json
{
  "name": "my-weather",
  "version": "1.0.0",
  "description": "Weather API",
  "handler": "handler.py",
  "language": "python",
  "apis": [
    {
      "name": "GetWeather",
      "path": "/weather",
      "method": "GET",
      "description": "Get weather for a city"
    }
  ]
}
```

### Publishing Plugins

Submit to community repository:
1. Fork [apiproviders](https://github.com/cuiJY-still-in-school/apiproviders)
2. Add your plugin JSON and handler
3. Submit a pull request

## Built-in Plugins

### quicksudo

Secure sudo wrapper for AI agents - execute privileged commands without exposing passwords.

```bash
# Set sudo key (do this locally, not via AI)
lian plugin exec quicksudo SetKey '{"key": "your-secret-key"}'

# Execute sudo command
lian plugin exec quicksudo Execute '{"command": "apt update"}'
```

## Connecting to AI Platforms

### OpenClaw

```bash
lian connect openclaw
```

This links lianAPI as a skill in OpenClaw at `~/.openclaw/skills/lian-api`

### OpenCode (via MCP)

```bash
lian connect opencode
```

This configures lianAPI as an MCP server for OpenCode. After connecting, you can use `opencode mcp list` to verify.

## Documentation

For full documentation, visit: [https://github.com/cuiJY-still-in-school/lianAPI/wiki](https://github.com/cuiJY-still-in-school/lianAPI/wiki)

## License

MIT License - see [LICENSE](LICENSE) for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Links

- [GitHub Repository](https://github.com/cuiJY-still-in-school/lianAPI)
- [Provider Definitions](https://github.com/cuiJY-still-in-school/apiproviders)
- [Releases](https://github.com/cuiJY-still-in-school/lianAPI/releases)
- [Plugin Development Guide](docs/PLUGIN_DEVELOPMENT.md)

## Feedback & Support

We welcome feedback, bug reports, and plugin submissions!

- **GitHub Issues**: [Open an issue](https://github.com/cuiJY-still-in-school/lianAPI/issues)
- **Email**: 13263101819@163.com
- **Email**: shortsubjayfire@gmail.com