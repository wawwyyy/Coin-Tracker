package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

func BanUserHandler(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Email  string `json:"email"`
		Reason string `json:"reason"`
	}

	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] == nil || session.Values["authenticated"] == false {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	adminLogin := session.Values["userLogin"].(string)
	hashedLogin := Encrypt(adminLogin, shift)
	adminLogin = hashedLogin

	err = json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	hashedEmail := Encrypt(requestData.Email, shift)
	originalEmail := requestData.Email
	requestData.Email = hashedEmail

	var adminUser User
	var targetUser User

	query := "SELECT login, email, is_admin, super_admin FROM users WHERE login = ?"
	err = db.QueryRow(query, adminLogin).Scan(&adminUser.Login, &adminUser.Email, &adminUser.IsAdmin, &adminUser.SuperAdmin)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if !adminUser.IsAdmin {
		http.Error(w, "NotAdmin", http.StatusForbidden)
		return
	}

	if isEmail(originalEmail) {
		query = "SELECT login, email, is_banned, is_admin, super_admin, unban_reason FROM users WHERE email = ?"
		err = db.QueryRow(query, requestData.Email).Scan(&targetUser.Login, &targetUser.Email, &targetUser.IsBanned, &targetUser.IsAdmin, &targetUser.SuperAdmin, &targetUser.UnBanReason)
	} else {
		query = "SELECT login, email, is_banned, is_admin, super_admin, unban_reason FROM users WHERE login = ?"
		err = db.QueryRow(query, requestData.Email).Scan(&targetUser.Login, &targetUser.Email, &targetUser.IsBanned, &targetUser.IsAdmin, &targetUser.SuperAdmin, &targetUser.UnBanReason)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "UserNotFound", http.StatusNotFound)
			return
		}
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if targetUser.SuperAdmin {
		http.Error(w, "CannotBanSuperAdmin", http.StatusForbidden)
		return
	}

	if !adminUser.SuperAdmin {
		if targetUser.IsAdmin {
			http.Error(w, "AdminCannotBanAdmin", http.StatusForbidden)
			return
		}
	}

	if targetUser.IsBanned {
		http.Error(w, "UserIsBanned", http.StatusConflict)
		return
	}

	banDate := time.Now()
	_, err = db.Exec("UPDATE users SET is_banned = TRUE, ban_date = ?, banned_by = ?, ban_reason = ? WHERE login = ? OR email = ?",
		banDate, adminUser.Email, requestData.Reason, targetUser.Login, targetUser.Email)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if targetUser.UnBanReason != nil && *targetUser.UnBanReason != "" {
		_, err = db.Exec("UPDATE users SET unban_reason = NULL, unban_date = NULL, unbanned_by = NULL WHERE login = ? OR email = ?",
			targetUser.Login, targetUser.Email)
		if err != nil {
			http.Error(w, "InternalServerError", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User  successfully banned"})
}

func UnBanUserHandler(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Email  string `json:"email"`
		Reason string `json:"reason"`
	}

	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] == nil || session.Values["authenticated"] == false {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	adminLogin := session.Values["userLogin"].(string)
	hashedLogin := Encrypt(adminLogin, shift)
	adminLogin = hashedLogin

	err = json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	hashedEmail := Encrypt(requestData.Email, shift)
	originalEmail := requestData.Email
	requestData.Email = hashedEmail

	var adminUser User
	var targetUser User

	query := "SELECT login, email, is_admin, super_admin FROM users WHERE login = ?"
	err = db.QueryRow(query, adminLogin).Scan(&adminUser.Login, &adminUser.Email, &adminUser.IsAdmin, &adminUser.SuperAdmin)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if !adminUser.IsAdmin {
		http.Error(w, "NotAdmin", http.StatusForbidden)
		return
	}

	if isEmail(originalEmail) {
		query = "SELECT login, email, is_banned, is_admin, super_admin, ban_reason FROM users WHERE email = ?"
		err = db.QueryRow(query, requestData.Email).Scan(&targetUser.Login, &targetUser.Email, &targetUser.IsBanned, &targetUser.IsAdmin, &targetUser.SuperAdmin, &targetUser.BanReason)
	} else {
		query = "SELECT login, email, is_banned, is_admin, super_admin, ban_reason FROM users WHERE login = ?"
		err = db.QueryRow(query, requestData.Email).Scan(&targetUser.Login, &targetUser.Email, &targetUser.IsBanned, &targetUser.IsAdmin, &targetUser.SuperAdmin, &targetUser.BanReason)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "UserNotFound", http.StatusNotFound)
			return
		}
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if targetUser.SuperAdmin {
		http.Error(w, "CannotUnBanSuperAdmin", http.StatusForbidden)
		return
	}

	if !adminUser.SuperAdmin {
		if targetUser.IsAdmin {
			http.Error(w, "AdminCannotUnBanAdmin", http.StatusForbidden)
			return
		}
	}

	if !targetUser.IsBanned {
		http.Error(w, "UserIsUnBanned", http.StatusConflict)
		return
	}

	UnbanDate := time.Now()
	_, err = db.Exec("UPDATE users SET is_banned = FALSE, unban_date = ?, unbanned_by = ?, unban_reason = ? WHERE login = ? OR email = ?",
		UnbanDate, adminUser.Email, requestData.Reason, targetUser.Login, targetUser.Email)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if targetUser.BanReason != nil && *targetUser.BanReason != "" {
		_, err = db.Exec("UPDATE users SET ban_reason = NULL, ban_date = NULL, banned_by = NULL WHERE login = ? OR email = ?",
			targetUser.Login, targetUser.Email)
		if err != nil {
			http.Error(w, "InternalServerError", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User  successfully unbanned"})
}

func AddAdminHandler(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Email  string `json:"email"`
		Reason string `json:"reason"`
	}

	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] == nil || session.Values["authenticated"] == false {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	adminLogin := session.Values["userLogin"].(string)
	hashedLogin := Encrypt(adminLogin, shift)
	adminLogin = hashedLogin

	err = json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	hashedEmail := Encrypt(requestData.Email, shift)
	originalEmail := requestData.Email
	requestData.Email = hashedEmail

	var adminUser User
	var targetUser User

	query := "SELECT login, email, is_admin, super_admin FROM users WHERE login = ?"
	err = db.QueryRow(query, adminLogin).Scan(&adminUser.Login, &adminUser.Email, &adminUser.IsAdmin, &adminUser.SuperAdmin)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if !adminUser.IsAdmin {
		http.Error(w, "NotAdmin", http.StatusForbidden)
		return
	}

	if !adminUser.SuperAdmin {
		http.Error(w, "NotSuperAdmin", http.StatusForbidden)
		return
	}

	if isEmail(originalEmail) {
		query = "SELECT login, email, is_banned, is_admin, super_admin, admin_remove_reason FROM users WHERE email = ?"
		err = db.QueryRow(query, requestData.Email).Scan(&targetUser.Login, &targetUser.Email, &targetUser.IsBanned, &targetUser.IsAdmin, &targetUser.SuperAdmin, &targetUser.AdminRemoveReason)
	} else {
		query = "SELECT login, email, is_banned, is_admin, super_admin, admin_remove_reason FROM users WHERE login = ?"
		err = db.QueryRow(query, requestData.Email).Scan(&targetUser.Login, &targetUser.Email, &targetUser.IsBanned, &targetUser.IsAdmin, &targetUser.SuperAdmin, &targetUser.AdminRemoveReason)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "UserNotFound", http.StatusNotFound)
			return
		}
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if targetUser.SuperAdmin {
		http.Error(w, "UserIsSuperAdmin", http.StatusForbidden)
		return
	}

	if targetUser.IsAdmin {
		http.Error(w, "UserIsAdmin", http.StatusForbidden)
		return
	}

	if targetUser.IsBanned {
		http.Error(w, "UserIsBanned", http.StatusConflict)
		return
	}

	addDate := time.Now()
	_, err = db.Exec("UPDATE users SET is_admin = TRUE, admin_add_date = ?, admin_added_by = ?, admin_add_reason = ? WHERE login = ? OR email = ?",
		addDate, adminUser.Email, requestData.Reason, targetUser.Login, targetUser.Email)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if targetUser.AdminRemoveReason != nil && *targetUser.AdminRemoveReason != "" {
		_, err = db.Exec("UPDATE users SET admin_remove_reason = NULL, admin_remove_date = NULL, admin_removed_by = NULL WHERE login = ? OR email = ?",
			targetUser.Login, targetUser.Email)
		if err != nil {
			http.Error(w, "InternalServerError", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User successfully banned"})
}

func DeleteAdminHandler(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Email  string `json:"email"`
		Reason string `json:"reason"`
	}

	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] == nil || session.Values["authenticated"] == false {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	adminLogin := session.Values["userLogin"].(string)
	hashedLogin := Encrypt(adminLogin, shift)
	adminLogin = hashedLogin

	err = json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	hashedEmail := Encrypt(requestData.Email, shift)
	originalEmail := requestData.Email
	requestData.Email = hashedEmail

	var adminUser User
	var targetUser User

	query := "SELECT login, email, is_admin, super_admin FROM users WHERE login = ?"
	err = db.QueryRow(query, adminLogin).Scan(&adminUser.Login, &adminUser.Email, &adminUser.IsAdmin, &adminUser.SuperAdmin)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if !adminUser.IsAdmin {
		http.Error(w, "NotAdmin", http.StatusForbidden)
		return
	}

	if !adminUser.SuperAdmin {
		http.Error(w, "NotSuperAdmin", http.StatusForbidden)
		return
	}

	if isEmail(originalEmail) {
		query = "SELECT login, email, is_banned, is_admin, super_admin, admin_add_reason FROM users WHERE email = ?"
		err = db.QueryRow(query, requestData.Email).Scan(&targetUser.Login, &targetUser.Email, &targetUser.IsBanned, &targetUser.IsAdmin, &targetUser.SuperAdmin, &targetUser.AdminAddReason)
	} else {
		query = "SELECT login, email, is_banned, is_admin, super_admin, admin_add_reason FROM users WHERE login = ?"
		err = db.QueryRow(query, requestData.Email).Scan(&targetUser.Login, &targetUser.Email, &targetUser.IsBanned, &targetUser.IsAdmin, &targetUser.SuperAdmin, &targetUser.AdminAddReason)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "UserNotFound", http.StatusNotFound)
			return
		}
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if targetUser.SuperAdmin {
		http.Error(w, "UserIsSuperAdmin", http.StatusForbidden)
		return
	}

	if !targetUser.IsAdmin {
		http.Error(w, "UserIsNtAdmin", http.StatusForbidden)
		return
	}

	removeDate := time.Now()
	_, err = db.Exec("UPDATE users SET is_admin = FALSE, admin_remove_date = ?, admin_removed_by = ?, admin_remove_reason = ? WHERE login = ? OR email = ?",
		removeDate, adminUser.Email, requestData.Reason, targetUser.Login, targetUser.Email)
	if err != nil {
		http.Error(w, "InternalServerError", http.StatusInternalServerError)
		return
	}

	if targetUser.AdminAddReason != nil && *targetUser.AdminAddReason != "" {
		_, err = db.Exec("UPDATE users SET admin_add_reason = NULL, admin_add_date = NULL, admin_added_by = NULL WHERE login = ? OR email = ?",
			targetUser.Login, targetUser.Email)
		if err != nil {
			http.Error(w, "InternalServerError", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User successfully banned"})
}
