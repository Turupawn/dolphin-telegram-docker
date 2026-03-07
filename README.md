# Funkyboy Telegram

Telegram bot that routes messages to funkyboy services and the LLM gateway.

## Setup

```bash
cp .env.example .env
# Edit .env with your bot token from @BotFather
docker compose up -d --build
```

## Commands

| Command | Description |
|---|---|
| `/start` | Welcome message |
| `/chatid` | Get current chat's ID |
| `/alpacino <text>` | Send to LLM gateway (tier xs) |
| `<service> <text>` | Route to a registered service |

## Environment Variables

| Variable | Required | Description |
|---|---|---|
| `BOT_TOKEN` | Yes | Telegram bot token |
| `FUNKYBOY_URL` | No | LLM gateway URL (default: `http://funkyboy-llm:8090`) |
| `LOG_CHAT_ID` | No | Chat ID for audit logging |
| `THINKING_MSG` | No | Loading message (default: `Thinking...`) |
| `PREFIX` | No | LLM command prefix (default: `/alpacino`) |
| `SERVICES` | No | Service routing map (`name:url,name:url`) |
| `ALLOWED_CHATS` | No | Comma-separated allowed chat IDs |

## Architecture

- Go, single binary, long-polling
- Routes first word (accent-insensitive) to registered services
- Services can hold multi-turn sessions via `"pending": true` in response
- Runs on `funkyboy-llm-net` Docker network
