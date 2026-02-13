# Funkyboy Telegram

Telegram chatbot that connects to a Funkyboy AI backend.

## Setup

```bash
cp .env.example .env
# Edit .env with your bot token from @BotFather
```

## Commands

```bash
# Start (requires funkyboy-local-model running first)
docker compose up -d --build

# Stop
docker compose down

# Logs
docker logs -f funkyboy-telegram

# Rebuild after code changes
docker compose up -d --build bot
```

## Telegram Commands

| Command | Description |
|---|---|
| `/start` | Welcome message |
| `/chatid` | Get current chat's ID |

## Environment Variables

| Variable | Required | Description |
|---|---|---|
| `BOT_TOKEN` | Yes | Telegram bot token |
| `LOG_CHAT_ID` | No | Chat ID for message logging |
| `THINKING_MSG` | No | Loading message (default: "Thinking...") |
| `FUNKYBOY_LOCAL_MODEL_HOST` | No | Funkyboy instance name (default: funkyboy-local-model) |
| `FUNKYBOY_LOCAL_MODEL_PORT` | No | Funkyboy API port (default: 8080) |
| `PREFIX` | No | Required prefix on all messages (default: `/alpacino`) |
