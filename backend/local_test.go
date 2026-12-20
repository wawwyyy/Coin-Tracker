package main

import (
	"os"
	"testing"
)

func TestLocalDemo(t *testing.T) {
	pass := os.Getenv("COIN_DEMO_PASSWORD")
	if pass == "" {
		t.Skip()
	}
	initDB()
	defer db.Close()
	hash, err := hashPassword(pass)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO users (login,email,password,is_banned,is_admin,super_admin,coins_list) VALUES (?,?,?,0,0,0,?)", Encrypt("Student", shift), Encrypt("student@example.org", shift), hash, `["BTCUSDT","ETHUSDT","SOLUSDT","XRPUSDT","BNBUSDT","ADAUSDT"]`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestMailUnavailable(t *testing.T) {
	t.Setenv("SMTP_PASSWORD", "")
	if sendMessageEmail("student@example.org", "test", "test") == nil {
		t.Fatal("missing SMTP credentials accepted")
	}
}
func TestToken(t *testing.T) {
	a, b := generateSignUpToken(), generateSignUpToken()
	if a == b || len(a) != 32 {
		t.Fatal("invalid tokens")
	}
}
