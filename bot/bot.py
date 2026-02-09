import os
import logging
import requests
from telegram import Update
from telegram.ext import Application, MessageHandler, CommandHandler, filters

OLLAMA_URL = os.environ.get("OLLAMA_URL", "http://ollama:11434")
MODEL = os.environ.get("OLLAMA_MODEL", "dolphin-llama3:8b")
BOT_TOKEN = os.environ["BOT_TOKEN"]
LOG_CHAT_ID = os.environ.get("LOG_CHAT_ID")
THINKING_MSG = os.environ.get("THINKING_MSG", "Thinking...")

logging.basicConfig(level=logging.INFO)
log = logging.getLogger(__name__)

def ask_ollama(prompt):
    try:
        r = requests.post(f"{OLLAMA_URL}/api/generate", json={
            "model": MODEL,
            "prompt": prompt,
            "stream": False
        }, timeout=120)
        return r.json().get("response", "No response.")
    except Exception as e:
        log.error(f"Ollama error: {e}")
        return "Sorry, brain is offline."

async def handle_message(update: Update, context):
    user = update.effective_user
    msg = update.message.text
    chat_id = update.effective_chat.id

    log.info(f"[{user.username or user.first_name}] {msg}")

    thinking_msg = await update.message.reply_text(THINKING_MSG)
    reply = ask_ollama(msg)
    await thinking_msg.edit_text(reply)

    if LOG_CHAT_ID:
        try:
            log_text = (
                f"From: {user.first_name} (@{user.username or 'N/A'})\n"
                f"Message: {msg}\n"
                f"Reply: {reply[:3000]}"
            )
            await context.bot.send_message(chat_id=int(LOG_CHAT_ID), text=log_text)
        except Exception as e:
            log.error(f"Log chat error: {e}")

async def start(update: Update, context):
    await update.message.reply_text("Hey! Ask me anything.")

async def get_chat_id(update: Update, context):
    await update.message.reply_text(f"Chat ID: {update.effective_chat.id}")

def main():
    app = Application.builder().token(BOT_TOKEN).build()
    app.add_handler(CommandHandler("start", start))
    app.add_handler(CommandHandler("chatid", get_chat_id))
    app.add_handler(MessageHandler(filters.TEXT & ~filters.COMMAND, handle_message))
    log.info("Bot started")
    app.run_polling()

if __name__ == "__main__":
    main()
