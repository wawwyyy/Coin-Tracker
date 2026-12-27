package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/go-sql-driver/mysql"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func bindingRequest(w http.ResponseWriter, r *http.Request, data any) string {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", 405)
		return ""
	}
	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] != true {
		http.Error(w, "Unauthorized", 401)
		return ""
	}
	login, _ := session.Values["userLogin"].(string)
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if login == "" || media != "application/json" || decoder.Decode(data) != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "Invalid request", 400)
		return ""
	}
	return Encrypt(login, shift)
}

func digest(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

const requestSQL = `UPDATE users SET pending_telegram_id=?,
 telegram_id_token=?, telegram_id_token_del_time=TIMESTAMPADD(MINUTE,10,NOW())
 WHERE BINARY login=? AND is_banned=0 AND sign_up_token IS NULL
 AND telegram_verified_at IS NULL
 AND (telegram_id_token_del_time IS NULL OR telegram_id_token_del_time <= NOW())`

func submitTgIdHandler(w http.ResponseWriter, r *http.Request) {
	var data struct {
		ID string `json:"telegram_id"`
	}
	login := bindingRequest(w, r, &data)
	if login == "" {
		return
	}
	id, err := strconv.ParseInt(data.ID, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != data.ID {
		http.Error(w, "Invalid ID", 400)
		return
	}
	if !allowedChat(id) {
		http.Error(w, "Forbidden", 403)
		return
	}
	if bot == nil {
		http.Error(w, "Telegram unavailable", 503)
		return
	}
	var raw [16]byte
	if _, err = rand.Read(raw[:]); err != nil {
		http.Error(w, "Randomness unavailable", 500)
		return
	}
	code := hex.EncodeToString(raw[:])
	hash := digest(code)
	res, err := db.Exec(requestSQL, Encrypt(data.ID, shift), hash, login)
	if err != nil {
		http.Error(w, "Database error", 500)
		return
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		http.Error(w, "Already linked or pending", 409)
		return
	}
	msg := tg.NewMessage(id, "Код CoinTracker на 10 минут: "+code+
		"\nВведите его в своём профиле. Никому не передавайте код. Если вы не запрашивали привязку, игнорируйте сообщение.")
	if _, err = bot.Send(msg); err != nil {
		db.Exec(`UPDATE users SET pending_telegram_id=NULL, telegram_id_token=NULL,
        telegram_id_token_del_time=NULL WHERE BINARY login=? AND telegram_id_token=?`, login, hash)
		http.Error(w, "Telegram unavailable", 502)
		return
	}
	log.Print("binding_pending ttl=10m")
	w.WriteHeader(http.StatusAccepted)
}

const confirmSQL = `UPDATE users SET telegram_id=pending_telegram_id,
 telegram_verified_at=NOW(), pending_telegram_id=NULL,
 telegram_id_token=NULL, telegram_id_token_del_time=NULL
 WHERE BINARY login=? AND is_banned=0 AND sign_up_token IS NULL
 AND telegram_verified_at IS NULL AND pending_telegram_id IS NOT NULL
 AND telegram_id_token=? AND telegram_id_token_del_time>NOW()`

func confirmTelegramIdTokenHandler(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Code string `json:"telegram_id_token"`
	}
	login := bindingRequest(w, r, &data)
	if login == "" {
		return
	}
	code := strings.TrimSpace(data.Code)
	if len(code) != 32 {
		http.Error(w, "Invalid code", 400)
		return
	}
	res, err := db.Exec(confirmSQL, login, digest(code))
	if err != nil {
		var my *mysql.MySQLError
		if errors.As(err, &my) && my.Number == 1062 {
			db.Exec("UPDATE users SET pending_telegram_id=NULL,telegram_id_token=NULL,telegram_id_token_del_time=NULL WHERE BINARY login=? AND telegram_id_token=?", login, digest(code))
			http.Error(w, "Cannot link ID", 409)
		} else {
			http.Error(w, "Database error", 500)
		}
		return
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		http.Error(w, "Invalid or expired code", 403)
		return
	}
	log.Print("binding_verified")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func sendMessageTelegram(chatID int64, text string) error {
	msg := tg.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	reply, err := bot.Send(msg)
	if err == nil && strings.Contains(text, "[Исходный код проекта]") {
		for _, e := range reply.Entities {
			if e.Type == "text_link" && e.URL == "https://github.com/wawwyyy/Coin-Tracker" {
				log.Printf("aboutas_link_verified message_id=%d", reply.MessageID)
			}
		}
	}
	return err
}
