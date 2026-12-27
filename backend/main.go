package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func userPageHandler(w http.ResponseWriter, r *http.Request) {
	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] == nil || session.Values["authenticated"] == false {
		http.Redirect(w, r, "/public/CoinTracker.html", http.StatusFound)
		return
	}
	http.ServeFile(w, r, "./public/User.html")
}

func adminPageHandler(w http.ResponseWriter, r *http.Request) {
	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] == nil || session.Values["authenticated"] == false {
		http.Redirect(w, r, "/public/CoinTracker.html", http.StatusFound)
		return
	}
	login, _ := session.Values["userLogin"].(string)
	var allowed bool
	if db.QueryRow("SELECT (is_admin OR super_admin) AND NOT is_banned FROM users WHERE login=?", Encrypt(login, shift)).Scan(&allowed) != nil || !allowed {
		http.Error(w, "Forbidden", 403)
		return
	}
	http.ServeFile(w, r, "./public/Admin.html")
}

func profilePageHandler(w http.ResponseWriter, r *http.Request) {
	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] == nil || session.Values["authenticated"] == false {
		http.Redirect(w, r, "/public/CoinTracker.html", http.StatusFound)
		return
	}
	http.ServeFile(w, r, "./public/Profile.html")
}

func allowedChat(id int64) bool {
	if os.Getenv("COIN_TEST_TIMER") != "1" {
		return true
	}
	return id > 0 && strconv.FormatInt(id, 10) == os.Getenv("COIN_TEST_CHAT")
}

func main() {
	if os.Getenv("COIN_TEST_TIMER") == "1" {
		id, e := strconv.ParseInt(os.Getenv("COIN_TEST_CHAT"), 10, 64)
		if e != nil || !allowedChat(id) || os.Getenv("TELEGRAM_TOKEN") == "" {
			log.Fatal("Укажите личный тестовый чат и токен")
		}
	}
	// The library may include token-bearing request URLs in transport errors.
	tgbotapi.SetLogger(log.New(io.Discard, "", 0))

	mime.AddExtensionType(".css", "text/css")
	mime.AddExtensionType(".js", "application/javascript")
	mime.AddExtensionType(".png", "image/png")
	mime.AddExtensionType(".jpg", "image/jpeg")
	mime.AddExtensionType(".svg", "image/svg+xml")

	initDB()
	defer db.Close()

	if token := os.Getenv("TELEGRAM_TOKEN"); token != "" {

		worker, err := url.Parse(workerURL)
		if err != nil || worker.Scheme != "https" || worker.Hostname() == "" || worker.User != nil {
			log.Fatal("Укажите HTTPS-адрес сервиса прогноза в COIN_WORKER_URL")
		}
		bot, err = tgbotapi.NewBotAPIWithClient(token, tgbotapi.APIEndpoint, &http.Client{Timeout: 75 * time.Second})
		if err != nil {
			bot = nil
			log.Print("Telegram недоступен")
			if os.Getenv("COIN_TEST_TIMER") == "1" {
				log.Fatal("Проверьте токен и соединение")
			}
		} else {
			if os.Getenv("COIN_TEST_TIMER") == "1" && bot.Self.UserName != "CoinTrackerV2Bot" {
				log.Fatal("Ожидался @CoinTrackerV2Bot")
			}
			log.Printf("telegram_connected bot=@%s", bot.Self.UserName)
			go schedulePredictions()

			u := tgbotapi.NewUpdate(0)
			u.Timeout = 60
			updates := bot.GetUpdatesChan(u)
			go func() {
				for update := range updates {
					if update.Message == nil || !allowedChat(update.Message.Chat.ID) {
						continue
					}

					handleBotCommand(update)
				}
			}()
		}
	}

	http.HandleFunc("/public/User.html", userPageHandler)
	http.HandleFunc("/public/Admin.html", adminPageHandler)
	http.HandleFunc("/public/Profile.html", profilePageHandler)
	http.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("./public"))))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/public/CoinTracker.html", http.StatusFound)
	})

	http.HandleFunc("/api/recaptcha-site-key", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(os.Getenv("RECAPTCHA_SITE_KEY"))
	})
	http.HandleFunc("/api/checkToken", handleCheckToken)
	http.HandleFunc("/SignUp", registerHandler)
	http.HandleFunc("/LogIn", logInHandler)
	http.HandleFunc("/Recovery", recoveryHandler)
	http.HandleFunc("/api/confirmRecoveryToken", confirmRecoveryTokenHandler)
	http.HandleFunc("/api/SubmitRecovery", SubmitRecoveryTokenHandler)
	http.HandleFunc("/api/checkCookie", handleCheckCookie)
	http.HandleFunc("/api/authenticate", handleAuthentication)
	http.HandleFunc("/api/authenticateAdmin", handleAuthentication)
	http.HandleFunc("/api/logout", logoutHandler)
	http.HandleFunc("/api/submitTgId", submitTgIdHandler)
	http.HandleFunc("/api/confirmTelegramIdToken", confirmTelegramIdTokenHandler)

	http.HandleFunc("/api/symbols", func(w http.ResponseWriter, r *http.Request) {

		category := "spot"
		symbols, err := FetchAndPrintSymbols(category)
		if err != nil {
			http.Error(w, fmt.Sprintf("Ошибка: %v", err), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(symbols)
	})

	http.HandleFunc("/api/saveCoin", saveCoinHandler)
	http.HandleFunc("/api/removeCoin", removeCoinHandler)

	http.HandleFunc("/api/currentPrices", func(w http.ResponseWriter, r *http.Request) {

		category := "spot"
		symbols, err := FetchAndPrintSymbols(category)
		if err != nil {
			http.Error(w, fmt.Sprintf("Ошибка: %v", err), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(symbols)
	})

	http.HandleFunc("/BlockUser", BanUserHandler)
	http.HandleFunc("/UnBlockUser", UnBanUserHandler)
	http.HandleFunc("/AddAdmin", AddAdminHandler)
	http.HandleFunc("/DeleteAdmin", DeleteAdminHandler)
	http.HandleFunc("/api/gemini", geminiHandler)

	go cleanUpExpiredTokens()

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "25539"
	}

	fmt.Printf("Сервер успешно запущен: %s\n", domainURL)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, nil))
}

func handleBotCommand(update tgbotapi.Update) {
	switch update.Message.Text {
	case "/start":
		sendMessageTelegram(update.Message.Chat.ID, "Добро пожаловать в бота! Используйте /help для получения списка команд.")
	case "/help":
		helpMessage := "Доступные команды:\n" +
			"/start - Запустить бота\n" +
			"/help - Получить список команд\n" +
			"/getmyid - Получить ваш Telegram ID\n" +
			"/aboutas - Узнать о CoinTracker"
		sendMessageTelegram(update.Message.Chat.ID, helpMessage)
	case "/getmyid":
		userID := update.Message.Chat.ID
		sendMessageTelegram(update.Message.Chat.ID, fmt.Sprintf("Ваш ID: %d", userID))
	case "/aboutas":
		aboutMessage := "CoinTracker - это сайт, который позволяет сохранять выбранные криптомонеты и получать на них прогноз через Telegram бота. [Исходный код проекта](https://github.com/wawwyyy/Coin-Tracker)"
		sendMessageTelegram(update.Message.Chat.ID, aboutMessage)
	default:
		sendMessageTelegram(update.Message.Chat.ID, "Неизвестная команда. Используйте /help для получения списка доступных команд.")
	}
}
