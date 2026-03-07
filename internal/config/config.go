package config

import (
	"os"
	"strings"
)

type Config struct {
	BotToken     string
	FunkyboyURL  string
	LogChatID    string
	ThinkingMsg  string
	Prefix       string
	Services     map[string]string // service name → URL
	AllowedChats map[string]bool   // chat ID → allowed
}

func Load() *Config {
	return &Config{
		BotToken:     os.Getenv("BOT_TOKEN"),
		FunkyboyURL:  envOr("FUNKYBOY_URL", "http://funkyboy-llm:8090"),
		LogChatID:    os.Getenv("LOG_CHAT_ID"),
		ThinkingMsg:  envOr("THINKING_MSG", "Thinking..."),
		Prefix:       envOr("PREFIX", "/alpacino"),
		Services:     parseServices(os.Getenv("SERVICES")),
		AllowedChats: parseSet(os.Getenv("ALLOWED_CHATS")),
	}
}

// parseServices parses "name:http://host:port/path,name2:http://..." into a map.
func parseServices(s string) map[string]string {
	m := make(map[string]string)
	if s == "" {
		return m
	}
	for _, entry := range strings.Split(s, ",") {
		entry = strings.TrimSpace(entry)
		idx := strings.Index(entry, ":")
		if idx < 1 {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(entry[:idx]))
		url := strings.TrimSpace(entry[idx+1:])
		m[name] = url
	}
	return m
}

// parseSet parses "id1,id2,id3" into a set.
func parseSet(s string) map[string]bool {
	m := make(map[string]bool)
	if s == "" {
		return m
	}
	for _, v := range strings.Split(s, ",") {
		v = strings.TrimSpace(v)
		if v != "" {
			m[v] = true
		}
	}
	return m
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
