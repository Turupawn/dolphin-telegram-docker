# Dolphin Telegram Bot

Uncensored Telegram chatbot powered by Dolphin LLama3 8B running locally via Ollama + GPU.

## Setup

```bash
cp .env.example .env
# Edit .env with your bot token from @BotFather
```

## Commands

```bash
# Start Ollama
docker compose up -d dolphin

# Pull the base model (first time only, ~4.7GB)
docker exec dolphin ollama pull dolphin-llama3:8b

# Create the custom model from Modelfile
docker exec dolphin sh -c 'cat /dev/stdin | ollama create dolphin-unleashed -f -' < Modelfile

# Start the bot
docker compose up -d bot

# Stop everything
docker compose down

# Logs
docker logs -f dolphin-bot

# Rebuild after code changes
docker compose up -d --build bot
```

## Telegram Commands

| Command   | Description              |
|-----------|--------------------------|
| `/start`  | Welcome message          |
| `/chatid` | Get current chat's ID    |

## Environment Variables

| Variable       | Required | Description                  |
|----------------|----------|------------------------------|
| `BOT_TOKEN`    | Yes      | Telegram bot token           |
| `LOG_CHAT_ID`  | No       | Chat ID for message logging  |
| `THINKING_MSG` | No       | Loading message (default: "Thinking...") |
