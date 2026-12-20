package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Use real HTTP sessions, the application handlers and a temporary copy of
// the MySQL schema. Seed only pending states, never contact real chats here.
func TestBindingMySQL(t *testing.T) {
	dsn := os.Getenv("COIN_TEST_DSN")
	if dsn == "" {
		t.Skip("COIN_TEST_DSN not set")
	}
	if !strings.Contains(dsn, "/coin_test?") {
		t.Fatal("expected disposable coin_test")
	}
	oldDB, oldKey, oldBot := db, shift, bot
	defer func() { db, shift, bot = oldDB, oldKey, oldBot }()
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	shift = generateSignUpToken()
	bot = nil
	exec := func(q string, args ...any) int64 {
		r, e := db.Exec(q, args...)
		if e != nil {
			t.Fatal(e)
		}
		n, e := r.RowsAffected()
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	schema, err := os.ReadFile("../database/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	exec(strings.Replace(strings.Split(string(schema), ";")[0], "CREATE TABLE", "CREATE TEMPORARY TABLE", 1))
	mux := http.NewServeMux()
	mux.HandleFunc("/LogIn", logInHandler)
	mux.HandleFunc("/api/submitTgId", submitTgIdHandler)
	mux.HandleFunc("/api/confirmTelegramIdToken", confirmTelegramIdTokenHandler)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	post := func(label string, c *http.Client, route, body string, want int) {
		t.Helper()
		resp, e := c.Post(srv.URL+route, "application/json", bytes.NewBufferString(body))
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s HTTP %d want %d", label, resp.StatusCode, want)
		}
		t.Logf("%s HTTP %d", label, resp.StatusCode)
	}
	login := func(name string) *http.Client {
		pass := generateSignUpToken()
		h, e := hashPassword(pass)
		if e != nil {
			t.Fatal(e)
		}
		exec("INSERT INTO users(login,email,password,coins_list) VALUES(?,?,?,JSON_ARRAY('BTCUSDT'))", Encrypt(name, shift), Encrypt(name+"@example.org", shift), h)
		jar, _ := cookiejar.New(nil)
		c := &http.Client{Jar: jar}
		data, _ := json.Marshal(User{Login: name, Password: pass})
		post("login "+name, c, "/LogIn", string(data), 200)
		return c
	}
	a, b := login("Alpha"), login("Beta")
	ask := "/api/submitTgId"
	confirm := "/api/confirmTelegramIdToken"
	code := func(s string) string { return `{"telegram_id_token":"` + s + `"}` }
	pending := func(name string) string {
		val := generateSignUpToken()
		if exec(requestSQL, Encrypt("101", shift), digest(val), Encrypt(name, shift)) != 1 {
			t.Fatal("expected pending")
		}
		return val
	}
	count := func(want int) {
		rows, e := db.Query(recipientSQL, "BTCUSDT")
		if e != nil {
			t.Fatal(e)
		}
		defer rows.Close()
		n := 0
		for rows.Next() {
			n++
		}
		if rows.Err() != nil || n != want {
			t.Fatal("unexpected recipient count", n)
		}
		t.Logf("eligible recipients %d", n)
	}
	post("anonymous", srv.Client(), ask, `{"telegram_id":"101"}`, 401)
	post("login injection", a, ask, `{"telegram_id":"101","login":"Beta"}`, 400)
	post("trailing object", a, ask, `{"telegram_id":"101"}{"login":"Beta"}`, 400)
	post("group ID", a, ask, `{"telegram_id":"-101"}`, 400)
	first := pending("Alpha")
	count(0)
	post("foreign session", b, confirm, code(first), 403)
	post("incorrect", a, confirm, code(generateSignUpToken()), 403)
	exec("UPDATE users SET telegram_id_token_del_time=TIMESTAMPADD(SECOND,-1,NOW()) WHERE BINARY login=?", Encrypt("Alpha", shift))
	post("expired", a, confirm, code(first), 403)
	valid := pending("Alpha")
	post("superseded", a, confirm, code(first), 403)
	post("valid", a, confirm, code(valid), 200)
	post("replay", a, confirm, code(valid), 403)
	other := pending("Beta")
	post("second owner", b, confirm, code(other), 409)
	count(1)
	var ok int
	err = db.QueryRow("SELECT COUNT(*) FROM users WHERE BINARY login=? AND telegram_id=? AND telegram_verified_at IS NOT NULL AND pending_telegram_id IS NULL AND telegram_id_token IS NULL AND telegram_id_token_del_time IS NULL", Encrypt("Alpha", shift), Encrypt("101", shift)).Scan(&ok)
	if err != nil || ok != 1 {
		t.Fatal("owner or cleanup mismatch")
	}
	exec("UPDATE users SET is_banned=1 WHERE BINARY login=?", Encrypt("Alpha", shift))
	count(0)
}
