package main

import (
	"database/sql"
	"fmt"
	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

type fakeTransport struct{ got chan string }

func (f fakeTransport) Do(r *http.Request) (*http.Response, error) {
	body := `{"ok":true,"result":{"id":1,"is_bot":true}}`
	if strings.HasSuffix(r.URL.Path, "/sendMessage") {
		if err := r.ParseForm(); err != nil {
			return nil, err
		}
		f.got <- r.Form.Get("chat_id") + ":" + r.Form.Get("text")
		body = `{"ok":true,"result":{"message_id":12}}`
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}

// Requires a disposable MySQL database. Temporary tables shadow the real tables.
func TestTimerDelivery(t *testing.T) {
	dsn := os.Getenv("COIN_TEST_DSN")
	if dsn == "" {
		t.Skip("COIN_TEST_DSN not set")
	}
	if !strings.Contains(dsn, "/coin_test?") {
		t.Fatal("use disposable coin_test database")
	}
	oldDB, oldBot, key, url := db, bot, shift, workerURL
	defer func() { db, bot, shift, workerURL = oldDB, oldBot, key, url }()
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	shift = generateSignUpToken()
	exec := func(q string, args ...any) {
		if _, e := db.Exec(q, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec("CREATE TEMPORARY TABLE users (login VARCHAR(255) PRIMARY KEY,email VARCHAR(255),password TEXT,coins_list JSON,is_banned INT DEFAULT 0,sign_up_token TEXT,telegram_id VARCHAR(255) UNIQUE,telegram_id_token TEXT,telegram_id_token_del_time DATETIME,pending_telegram_id TEXT,telegram_verified_at DATETIME)")
	exec("CREATE TEMPORARY TABLE coin_prices (symbol VARCHAR(50),price DOUBLE,timestamp DATETIME DEFAULT CURRENT_TIMESTAMP)")
	for i := 1; i <= 3; i++ {
		exec(`INSERT INTO users(login,email,password,coins_list) VALUES(?,?,'x','["BTCUSDT"]')`, fmt.Sprint(i), fmt.Sprint(i))
		exec(requestSQL, Encrypt(fmt.Sprint(100+i), shift), digest(fmt.Sprint(i)), fmt.Sprint(i))
		if i != 2 {
			exec(confirmSQL, fmt.Sprint(i), digest(fmt.Sprint(i)))
		}
	}
	for i := 0; i < 30; i++ {
		exec("INSERT INTO coin_prices(symbol,price) VALUES('BTCUSDT',?)", 100+i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"probUp":0.55,"predictedPrice":120}`)
	}))
	defer srv.Close()
	workerURL = srv.URL
	got := make(chan string, 16)
	bot, err = tg.NewBotAPIWithClient("", "https://local.invalid/bot%s/%s", fakeTransport{got})
	if err != nil {
		t.Fatal(err)
	}
	for round := 0; round < 2; round++ {
		stop, done := make(chan struct{}), make(chan struct{})
		go func() { defer close(done); runTimer(150*time.Millisecond, stop) }()
		seen := map[string]bool{}
		for len(seen) < 2 {
			select {
			case s := <-got:
				id := strings.SplitN(s, ":", 2)[0]
				if (id != "101" && id != "103") || seen[id] || !strings.Contains(s, "BTCUSDT") {
					t.Errorf("unexpected %s", s)
					close(stop)
					<-done
					return
				}
				seen[id] = true
			case <-time.After(5 * time.Second):
				close(stop)
				<-done
				t.Fatal("timer timeout")
			}
		}
		close(stop)
		<-done
		if len(got) != 0 {
			t.Fatal("extra delivery")
		}
	}
}
