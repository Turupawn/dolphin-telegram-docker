package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/funkyboy/telegram/internal/config"
)

var (
	cfg  *config.Config
	log  *slog.Logger
	bot  *tgbotapi.BotAPI
	http_ = &http.Client{Timeout: 120 * time.Second}

	// active service sessions: chatID → serviceURL
	mu       sync.Mutex
	sessions = make(map[string]string)
)

func main() {
	log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	log.Info("FUNKYBOY-TELEGRAM starting")

	cfg = config.Load()
	if cfg.BotToken == "" {
		log.Error("BOT_TOKEN is required")
		os.Exit(1)
	}

	var err error
	bot, err = tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		log.Error("failed to create bot", "err", err)
		os.Exit(1)
	}

	log.Info("authorized", "bot", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	log.Info("FUNKYBOY-TELEGRAM online")
	for update := range updates {
		if update.Message == nil {
			continue
		}
		go handleUpdate(update)
	}
}

func handleUpdate(update tgbotapi.Update) {
	msg := update.Message
	text := strings.TrimSpace(msg.Text)
	if text == "" {
		return
	}

	chatID := strconv.FormatInt(msg.Chat.ID, 10)
	username := msg.From.UserName
	firstName := msg.From.FirstName
	who := username
	if who == "" {
		who = firstName
	}

	// Commands
	if msg.IsCommand() {
		switch msg.Command() {
		case "start":
			send(msg.Chat.ID, "Hey! Ask me anything.")
			return
		case "chatid":
			send(msg.Chat.ID, fmt.Sprintf("Chat ID: %d", msg.Chat.ID))
			return
		}
		// Fall through for unrecognized commands (e.g. /alpacino)
	}

	var reply string

	// 1. Active session → route to session service
	mu.Lock()
	serviceURL, hasSession := sessions[chatID]
	mu.Unlock()

	if hasSession {
		if !isAllowed(chatID) {
			mu.Lock()
			delete(sessions, chatID)
			mu.Unlock()
			return
		}
		log.Info("session message", "user", who, "msg", text)
		thinkingMsg := sendThinking(msg.Chat.ID, msg.MessageID)
		resp, pending := askService(serviceURL, text, chatID)
		if resp == "" {
			resp = "Service offline"
		}
		mu.Lock()
		if pending {
			sessions[chatID] = serviceURL
		} else {
			delete(sessions, chatID)
		}
		mu.Unlock()
		editMessage(thinkingMsg, resp)
		reply = resp
	} else {
		// 2. Match first word to service
		parts := strings.SplitN(text, " ", 2)
		firstWord := stripAccents(strings.ToLower(parts[0]))
		svcURL, found := cfg.Services[firstWord]

		if found {
			if !isAllowed(chatID) {
				return
			}
			log.Info("service message", "user", who, "service", firstWord, "msg", text)
			serviceText := ""
			if len(parts) > 1 {
				serviceText = parts[1]
			}
			thinkingMsg := sendThinking(msg.Chat.ID, msg.MessageID)
			resp, pending := askService(svcURL, serviceText, chatID)
			if resp == "" {
				resp = parts[0] + " offline"
			}
			if pending {
				mu.Lock()
				sessions[chatID] = svcURL
				mu.Unlock()
			}
			editMessage(thinkingMsg, resp)
			reply = resp
		} else if strings.HasPrefix(text, cfg.Prefix) {
			// 3. PREFIX → LLM gateway
			prompt := strings.TrimSpace(text[len(cfg.Prefix):])
			if prompt == "" {
				return
			}
			log.Info("llm message", "user", who, "prompt", prompt)
			thinkingMsg := sendThinking(msg.Chat.ID, msg.MessageID)
			resp := askGateway(prompt)
			editMessage(thinkingMsg, resp)
			reply = resp
		} else {
			return
		}
	}

	// Log to audit chat
	if cfg.LogChatID != "" && reply != "" {
		logChatID, err := strconv.ParseInt(cfg.LogChatID, 10, 64)
		if err != nil {
			return
		}
		logText := fmt.Sprintf("From: %s (@%s)\nMessage: %s\nReply: %s",
			firstName, orNA(username), text, truncate(reply, 3000))
		logMsg := tgbotapi.NewMessage(logChatID, logText)
		if _, err := bot.Send(logMsg); err != nil {
			log.Error("log chat error", "err", err)
		}
	}
}

// askGateway calls the LLM gateway with tier=xs.
func askGateway(prompt string) string {
	body, _ := json.Marshal(map[string]string{
		"prompt": prompt,
		"tier":   "xs",
	})
	resp, err := http_.Post(cfg.FunkyboyURL+"/v1/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		log.Error("gateway error", "err", err)
		return "Sorry, brain is offline."
	}
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Error("gateway decode error", "err", err)
		return "Sorry, brain is offline."
	}
	if result.Response == "" {
		return "No response."
	}
	return result.Response
}

// askService calls a service API and returns (response, pending).
func askService(url, message, chatID string) (string, bool) {
	body, _ := json.Marshal(map[string]string{
		"message": message,
		"chat_id": chatID,
	})
	resp, err := http_.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Error("service error", "url", url, "err", err)
		return "", false
	}
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
		Pending  bool   `json:"pending"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Error("service decode error", "err", err)
		return "", false
	}
	if result.Response == "" {
		result.Response = "No response."
	}
	return result.Response, result.Pending
}

// stripAccents removes combining marks (e.g. corazón → corazon).
func stripAccents(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isAllowed(chatID string) bool {
	if len(cfg.AllowedChats) == 0 {
		return false
	}
	return cfg.AllowedChats[chatID]
}

func sendThinking(chatID int64, replyTo int) tgbotapi.Message {
	msg := tgbotapi.NewMessage(chatID, cfg.ThinkingMsg)
	msg.ReplyToMessageID = replyTo
	sent, err := bot.Send(msg)
	if err != nil {
		log.Error("send thinking error", "err", err)
	}
	return sent
}

func editMessage(msg tgbotapi.Message, text string) {
	if msg.MessageID == 0 {
		return
	}
	edit := tgbotapi.NewEditMessageText(msg.Chat.ID, msg.MessageID, text)
	if _, err := bot.Send(edit); err != nil {
		log.Error("edit message error", "err", err)
	}
}

func send(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := bot.Send(msg); err != nil {
		log.Error("send error", "err", err)
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func orNA(s string) string {
	if s == "" {
		return "N/A"
	}
	return s
}
