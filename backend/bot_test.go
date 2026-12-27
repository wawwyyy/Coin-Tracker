package main

import (
	"encoding/json"
	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type localTelegram struct{ messages []string }

func (c *localTelegram) Do(r *http.Request) (*http.Response, error) {
	body := `{"ok":true,"result":{"id":1,"is_bot":true}}`
	if strings.HasSuffix(r.URL.Path, "/sendMessage") {
		if err := r.ParseForm(); err != nil {
			return nil, err
		}
		if r.Form.Get("chat_id") == "424242" && r.Form.Get("parse_mode") == "Markdown" {
			c.messages = append(c.messages, r.Form.Get("text"))
		}
		body = `{"ok":true,"result":{"message_id":1}}`
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestBotCommands(t *testing.T) {
	c := &localTelegram{}
	old := bot
	defer func() { bot = old }()
	var err error
	bot, err = tg.NewBotAPIWithClient("", "https://local.invalid/bot%s/%s", c)
	if err != nil {
		t.Fatal(err)
	}
	var result [][2]string
	for _, tc := range [][2]string{{"/start", "Добро пожаловать"}, {"/help", "/getmyid"}, {"/getmyid", "Ваш ID: 424242"}, {"/aboutas", "https://github.com/wawwyyy/Coin-Tracker"}, {"/unknown", "Неизвестная команда"}} {
		t.Run(tc[0], func(t *testing.T) {
			n := len(c.messages)
			handleBotCommand(tg.Update{Message: &tg.Message{Text: tc[0], Chat: &tg.Chat{ID: 424242}}})
			if len(c.messages) != n+1 || !strings.Contains(c.messages[n], tc[1]) {
				t.Fatal("unexpected reply")
			}
			result = append(result, [2]string{tc[0], c.messages[n]})
		})
	}
	if path := os.Getenv("BOT_TEST_REPORT"); path != "" && !t.Failed() {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
}
