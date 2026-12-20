package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func verifyRecaptcha(recaptchaResponse string) (bool, error) {
	resp, err := http.PostForm("https://www.google.com/recaptcha/api/siteverify",
		url.Values{
			"secret":   {secretKey},
			"response": {recaptchaResponse},
		})
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	var recaptchaResp RecaptchaResponse
	if err := json.NewDecoder(resp.Body).Decode(&recaptchaResp); err != nil {
		return false, err
	}

	return recaptchaResp.Success, nil
}

func sendMessageEmail(email, subject, body string) error {
	smtpHost := "smtp.yandex.ru"
	smtpPort := "587"
	username := os.Getenv("SMTP_USER")
	password := os.Getenv("SMTP_PASSWORD")
	if username == "" || password == "" {
		return fmt.Errorf("SMTP не настроен")
	}

	subject = "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(subject)) + "?="

	msg := []byte("From: " + username + "\r\n" +
		"To: " + email + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"\r\n" +
		body + "\r\n")

	auth := smtp.PlainAuth("", username, password, smtpHost)

	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, username, []string{email}, msg)
	if err != nil {
		return fmt.Errorf("Ошибка при отправке: %w", err)
	}

	return nil
}

func generateSignUpToken() string {
	var token [16]byte
	rand.Read(token[:])
	return fmt.Sprintf("%x", token)
}

func isPasswordStrong(password string) bool {
	if len(password) < 8 {
		return false
	}
	hasUpper := false
	hasLower := false
	hasDigit := false

	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= '0' && char <= '9':
			hasDigit = true
		}
	}

	return hasUpper && hasLower && hasDigit
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func Encrypt(plaintext, key string) string {
	encrypted := make([]byte, len(plaintext))
	for i := 0; i < len(plaintext); i++ {
		encrypted[i] = plaintext[i] ^ key[i%len(key)]
	}
	return base64.StdEncoding.EncodeToString(encrypted)
}

func caesarDecrypt(ciphertext, key string) string {
	ciphertextBytes, _ := base64.StdEncoding.DecodeString(ciphertext)
	decrypted := make([]byte, len(ciphertextBytes))
	for i := 0; i < len(ciphertextBytes); i++ {
		decrypted[i] = ciphertextBytes[i] ^ key[i%len(key)]
	}
	return string(decrypted)
}

func isEmail(input string) bool {
	return strings.Contains(input, "@") && strings.Contains(input, ".")
}

func joinHistory(history []string) string {
	return fmt.Sprintf("%s", history)
}
