package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func registerHandler(w http.ResponseWriter, r *http.Request) {
	var user User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Badrequest", http.StatusBadRequest)
		return
	}

	if !isPasswordStrong(user.Password) {
		http.Error(w, "PasswordIsTooWeak", http.StatusBadRequest)
		return
	}

	hashedEmail := Encrypt(user.Email, shift)
	originalEmail := user.Email
	user.Email = hashedEmail

	var existingUser User
	err = db.QueryRow("SELECT login, email, sign_up_token FROM users WHERE email = ?", user.Email).Scan(&existingUser.Login, &existingUser.Email, &existingUser.SignUpToken)
	if err == nil {
		if existingUser.SignUpToken == nil {
			http.Error(w, "UserAlreadyExistsWithEmailAndNoToken", http.StatusConflict)
		} else {
			http.Error(w, "UserAlreadyExistsWithEmailAndHasToken", http.StatusConflict)
		}
		return
	} else if err != sql.ErrNoRows {
		log.Println("Ошибка при проверке существующего пользователя по email:", err)
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	hashedLogin := Encrypt(user.Login, shift)
	user.Login = hashedLogin

	err = db.QueryRow("SELECT login, email, sign_up_token FROM users WHERE login = ?", user.Login).Scan(&existingUser.Login, &existingUser.Email, &existingUser.SignUpToken)
	if err == nil {
		http.Error(w, "UserAlreadyExistsWithLogin", http.StatusConflict)
		return
	} else if err != sql.ErrNoRows {
		log.Println("Ошибка при проверке существующего пользователя по логину:", err)
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	signUpToken := generateSignUpToken()
	user.SignUpToken = &signUpToken
	t := time.Now().Add(time.Hour)
	user.SignUpTokenDelTime = &t

	subject := "Подтверждение регистрации"
	body := fmt.Sprintf("Пожалуйста, подтвердите вашу регистрацию, перейдя по следующей ссылке: %s/public/CoinTracker.html?token=%s", domainURL, *user.SignUpToken)
	err = sendMessageEmail(originalEmail, subject, body)
	if err != nil {
		log.Println("Ошибка при отправке письма:", err)
		http.Error(w, "MailUnavailable", 503)
		return
	}

	hashedPassword, err := hashPassword(user.Password)
	if err != nil {
		log.Println("Ошибка при хэшировании пароля:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	user.Password = hashedPassword

	user.RecoveryToken = nil
	user.RecoveryTokenDelTime = nil
	user.TelegramIDToken = nil
	user.TelegramIDTokenDelTime = nil
	user.TelegramID = nil
	user.IsBanned = false
	user.BanDate = nil
	user.BannedBy = nil
	user.BanReason = nil
	user.UnBanDate = nil
	user.UnBannedBy = nil
	user.UnBanReason = nil
	user.IsAdmin = false
	user.AdminAddDate = nil
	user.AdminAddedBy = nil
	user.AdminAddReason = nil
	user.AdminRemoveDate = nil
	user.AdminRemovedBy = nil
	user.AdminRemoveReason = nil
	user.SuperAdmin = false
	user.CoinsList = []string{}

	coinsJSON, _ := json.Marshal(user.CoinsList)

	query := `
        INSERT INTO users (
            login, email, password, telegram_id, is_banned, ban_date, banned_by, ban_reason,
            unban_date, unbanned_by, unban_reason, is_admin, admin_add_date, admin_added_by,
            admin_add_reason, admin_remove_date, admin_removed_by, admin_remove_reason,
            super_admin, sign_up_token, sign_up_token_del_time, recovery_token,
            recovery_token_del_time, coins_list, telegram_id_token, telegram_id_token_del_time
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `

	_, err = db.Exec(query,
		user.Login, user.Email, user.Password, user.TelegramID, user.IsBanned, user.BanDate, user.BannedBy, user.BanReason, user.UnBanDate, user.UnBannedBy, user.UnBanReason, user.IsAdmin, user.AdminAddDate, user.AdminAddedBy, user.AdminAddReason, user.AdminRemoveDate, user.AdminRemovedBy, user.AdminRemoveReason, user.SuperAdmin, user.SignUpToken, user.SignUpTokenDelTime, user.RecoveryToken, user.RecoveryTokenDelTime, string(coinsJSON), user.TelegramIDToken, user.TelegramIDTokenDelTime)
	if err != nil {
		log.Println("Ошибка при вставке пользователя в базу данных:", err)
		http.Error(w, "UserAlreadySignUp", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
}

func handleCheckToken(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil || requestData.Token == "" {
		json.NewEncoder(w).Encode(map[string]string{"error": "NoToken"})
		return
	}

	log.Println("---> Получен запрос на проверку токена:", requestData.Token)

	var user User
	err := db.QueryRow("SELECT login, email, sign_up_token_del_time FROM users WHERE sign_up_token = ?", requestData.Token).Scan(&user.Login, &user.Email, &user.SignUpTokenDelTime)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("Токен не найден в базе: %s", requestData.Token)
			json.NewEncoder(w).Encode(map[string]bool{"success": false})
			return
		}
		log.Printf("Ошибка БД при поиске токена: %v", err)
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if user.SignUpTokenDelTime != nil && time.Now().After(*user.SignUpTokenDelTime) {
		log.Printf("Токен просрочен для пользователя: %s", user.Login)
		json.NewEncoder(w).Encode(map[string]bool{"success": false})
		return
	}

	_, err = db.Exec("UPDATE users SET sign_up_token = NULL, sign_up_token_del_time = NULL WHERE login = ?", user.Login)
	if err != nil {
		log.Printf("Ошибка при очистке токена: %v", err)
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	log.Print("Аккаунт активирован")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func recoveryHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody struct {
		Email string `json:"email"`
	}

	err := json.NewDecoder(r.Body).Decode(&requestBody)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	hashedEmail := Encrypt(requestBody.Email, shift)
	originalEmail := requestBody.Email
	requestBody.Email = hashedEmail

	var user User
	err = db.QueryRow("SELECT login, email, is_banned, sign_up_token, sign_up_token_del_time, recovery_token, recovery_token_del_time FROM users WHERE email = ?", requestBody.Email).Scan(&user.Login, &user.Email, &user.IsBanned, &user.SignUpToken, &user.SignUpTokenDelTime, &user.RecoveryToken, &user.RecoveryTokenDelTime)

	if err == sql.ErrNoRows {
		http.Error(w, "UserNotFound", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if user.SignUpToken != nil && *user.SignUpToken != "" && user.SignUpTokenDelTime != nil {
		http.Error(w, "UserHasToken", http.StatusForbidden)
		return
	}

	if user.IsBanned {
		http.Error(w, "UserIsBanned", http.StatusForbidden)
		return
	}

	if user.RecoveryToken != nil && *user.RecoveryToken != "" && user.RecoveryTokenDelTime != nil {
		http.Error(w, "UserHasRecoveryToken", http.StatusForbidden)
		return
	}

	recoveryToken := generateSignUpToken()
	user.RecoveryToken = &recoveryToken
	t := time.Now().Add(time.Hour)
	user.RecoveryTokenDelTime = &t

	_, err = db.Exec("UPDATE users SET recovery_token = ?, recovery_token_del_time = ? WHERE email = ?", user.RecoveryToken, user.RecoveryTokenDelTime, user.Email)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	subject := "Восстановление пароля"
	body := fmt.Sprintf("Пожалуйста, восстановите ваш пароль, перейдя по следующей ссылке: %s/public/Recovery.html?recovery_token=%s", domainURL, *user.RecoveryToken)
	err = sendMessageEmail(originalEmail, subject, body)
	if err != nil {
		log.Println("Ошибка при отправке письма:", err)
		if _, cleanupErr := db.Exec("UPDATE users SET recovery_token=NULL,recovery_token_del_time=NULL WHERE email=? AND recovery_token=?", user.Email, user.RecoveryToken); cleanupErr != nil {
			log.Print(cleanupErr)
		}
		http.Error(w, "MailUnavailable", 503)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Письмо с ссылкой на восстановление пароля отправлено!"})
}

func confirmRecoveryTokenHandler(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		RecoveryToken string `json:"recovery_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil || requestData.RecoveryToken == "" {
		http.Error(w, "NoRecoveryToken", http.StatusBadRequest)
		return
	}

	var user User
	err := db.QueryRow("SELECT login FROM users WHERE recovery_token = ? AND recovery_token_del_time > NOW()", requestData.RecoveryToken).Scan(&user.Login)

	if err != nil {
		if err == sql.ErrNoRows {
			json.NewEncoder(w).Encode(map[string]bool{"success": false})
			return
		}
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func SubmitRecoveryTokenHandler(w http.ResponseWriter, r *http.Request) {
	var requestBody struct {
		RecoveryPassword string `json:"RecoveryPassword"`
		RecoveryToken    string `json:"recovery_token"`
	}

	err := json.NewDecoder(r.Body).Decode(&requestBody)
	if err != nil || requestBody.RecoveryToken == "" || requestBody.RecoveryPassword == "" {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	if !isPasswordStrong(requestBody.RecoveryPassword) {
		http.Error(w, "PasswordIsTooWeak", http.StatusBadRequest)
		return
	}

	var user User
	err = db.QueryRow("SELECT login FROM users WHERE recovery_token = ? AND recovery_token_del_time > NOW()", requestBody.RecoveryToken).Scan(&user.Login)
	if err == sql.ErrNoRows {
		http.Error(w, "UserNotFound", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	hashedPassword, err := hashPassword(requestBody.RecoveryPassword)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	result, err := db.Exec("UPDATE users SET password=?, recovery_token=NULL, recovery_token_del_time=NULL WHERE recovery_token=? AND recovery_token_del_time > NOW()", hashedPassword, requestBody.RecoveryToken)
	if err != nil {
		http.Error(w, "InternalServerError", 500)
		return
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		http.Error(w, "InvalidToken", 400)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Пароль успешно изменен!"})
}

func logInHandler(w http.ResponseWriter, r *http.Request) {
	var user User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	hashedLogin := Encrypt(user.Login, shift)
	originalLogin := user.Login
	user.Login = hashedLogin

	var storedUser User
	var query string
	if isEmail(originalLogin) {
		query = "SELECT login, email, password, is_banned, is_admin, sign_up_token, sign_up_token_del_time, recovery_token, recovery_token_del_time FROM users WHERE email = ?"
		err = db.QueryRow(query, user.Login).Scan(&storedUser.Login, &storedUser.Email, &storedUser.Password, &storedUser.IsBanned, &storedUser.IsAdmin, &storedUser.SignUpToken, &storedUser.SignUpTokenDelTime, &storedUser.RecoveryToken, &storedUser.RecoveryTokenDelTime)
	} else {
		query = "SELECT login, email, password, is_banned, is_admin, sign_up_token, sign_up_token_del_time, recovery_token, recovery_token_del_time FROM users WHERE login = ?"
		err = db.QueryRow(query, user.Login).Scan(&storedUser.Login, &storedUser.Email, &storedUser.Password, &storedUser.IsBanned, &storedUser.IsAdmin, &storedUser.SignUpToken, &storedUser.SignUpTokenDelTime, &storedUser.RecoveryToken, &storedUser.RecoveryTokenDelTime)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "UserNotFound", http.StatusUnauthorized)
			return
		}
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if storedUser.SignUpToken != nil && *storedUser.SignUpToken != "" && storedUser.SignUpTokenDelTime != nil {
		http.Error(w, "UserHasToken", http.StatusForbidden)
		return
	}

	if storedUser.RecoveryToken != nil && *storedUser.RecoveryToken != "" && storedUser.RecoveryTokenDelTime != nil {
		http.Error(w, "UserHasRecoveryToken", http.StatusForbidden)
		return
	}

	if storedUser.IsBanned {
		http.Error(w, "UserIsBanned", http.StatusForbidden)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(storedUser.Password), []byte(user.Password))
	if err != nil {
		http.Error(w, "InvalidCredentials", http.StatusUnauthorized)
		return
	}

	session, _ := store.Get(r, "session-name")
	session.Values["authenticated"] = true
	session.Values["userLogin"] = caesarDecrypt(storedUser.Login, shift)
	session.Values["rememberMe"] = user.RememberMe
	session.Save(r, w)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Login successful"})
}

func handleCheckCookie(w http.ResponseWriter, r *http.Request) {
	session, err := store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	rememberMe, ok := session.Values["rememberMe"].(bool)
	if !ok || !rememberMe {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

func handleAuthentication(w http.ResponseWriter, r *http.Request) {
	session, err := store.Get(r, "session-name")
	login, _ := session.Values["userLogin"].(string)
	if err == nil && session.Values["authenticated"] == true && login != "" {

		hashedLogin := Encrypt(login, shift)
		originalLogin := login
		login = hashedLogin

		var coinsJSON []byte
		var coinsList []string
		var isAdmin bool
		var isSuperAdmin bool
		var telegramID sql.NullString
		var pending bool
		var email string

		err = db.QueryRow("SELECT coins_list, email, is_admin, IF(telegram_verified_at IS NOT NULL,telegram_id,NULL), IFNULL(pending_telegram_id IS NOT NULL AND telegram_id_token_del_time>NOW(),0), super_admin FROM users WHERE BINARY login = ?", login).Scan(&coinsJSON, &email, &isAdmin, &telegramID, &pending, &isSuperAdmin)

		if err == nil {
			if len(coinsJSON) > 0 {
				json.Unmarshal(coinsJSON, &coinsList)
			}
			if coinsList == nil {
				coinsList = []string{}
			}

			hashedEmail := caesarDecrypt(email, shift)
			email = hashedEmail

			var decryptedTelegramID string
			if telegramID.Valid {
				decryptedTelegramID = caesarDecrypt(telegramID.String, shift)
			}

			response := map[string]interface{}{
				"success":          true,
				"login":            originalLogin,
				"email":            email,
				"is_admin":         isAdmin,
				"telegram_id":      decryptedTelegramID,
				"telegram_pending": pending,
				"super_admin":      isSuperAdmin,
				"coins":            coinsList,
			}

			json.NewEncoder(w).Encode(response)
			return
		}
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"success": false})
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	session, err := store.Get(r, "session-name")
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	session.Options.MaxAge = -1
	session.Values = make(map[interface{}]interface{})
	session.Save(r, w)

	json.NewEncoder(w).Encode(map[string]string{"message": "Logout successful"})
}
