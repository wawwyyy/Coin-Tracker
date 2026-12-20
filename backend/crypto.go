package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

// Добавь структуры для общения с воркером
type PredictionRequest struct {
	Prices []float64 `json:"prices"`
}

type PredictionResponse struct {
	ProbUp         *float64 `json:"probUp"`
	PredictedPrice float64  `json:"predictedPrice"`
	ReturnPred     float64  `json:"returnPred"`
	Error          string   `json:"error"`
}

func FetchAndPrintSymbols(category string) ([]Symbol, error) {
	url := fmt.Sprintf("https://api.bybit.com/v5/market/tickers?category=%s", category)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("создания запроса: %v", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("выполнения запроса: %v", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("чтения ответа: %v", err)
	}

	var response Response
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("декодирования JSON: %v", err)
	}

	if response.RetCode != 0 {
		return nil, fmt.Errorf("API: %s", response.RetMsg)
	}

	var symbols []Symbol
	for _, coin := range response.Result.List {
		symbols = append(symbols, Symbol{
			Symbol: coin.Symbol,
			Price:  coin.Price,
		})
		if os.Getenv("COIN_TEST_TIMER") == "1" {
			continue
		}
		_, err := db.Exec("INSERT INTO coin_prices (symbol, price) VALUES (?, ?)", coin.Symbol, float64(coin.Price))
		if err != nil {
			log.Printf("Ошибка сохранения цены %s: %v", coin.Symbol, err)
		}
	}

	return symbols, nil
}
func predictPrice(symbol string) (string, error) {
	var prices []float64
	// Нам нужно 21+ значение для окна в 20 элементов (согласно коду заказчика)
	rows, err := db.Query("SELECT price FROM coin_prices WHERE symbol = ? ORDER BY timestamp DESC LIMIT 30", symbol)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	for rows.Next() {
		var price float64
		if err := rows.Scan(&price); err != nil {
			return "", err
		}
		prices = append(prices, price)
	}

	if len(prices) < 21 {
		return "", fmt.Errorf("меньше 21 наблюдения")
	}

	// Отправляем данные воркеру
	reqBody, _ := json.Marshal(PredictionRequest{Prices: prices})
	// The forecast endpoint is configured at deployment.
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Post(workerURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("ошибка запроса к нейросети: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("forecast status %d", resp.StatusCode)
	}
	var result PredictionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("ошибка парсинга ответа: %v", err)
	}

	if result.Error != "" || result.ProbUp == nil || *result.ProbUp < 0 || *result.ProbUp > 1 || result.PredictedPrice <= 0 {
		return "", fmt.Errorf("invalid forecast response")
	}
	log.Printf("forecast_ok http=200 inputs=%d", len(prices))

	// Формируем сообщение на основе вероятности (ProbUp)
	direction := "📉 Снижение"
	emoji := "🔻"
	if *result.ProbUp > 0.5 {
		direction = "📈 Рост"
		emoji = "🚀"
	}

	return fmt.Sprintf(
		"%s Прогноз для %s: %s\nВероятность роста: %.1f%%\nЦель: %.2f",
		emoji, symbol, direction, *result.ProbUp*100, result.PredictedPrice,
	), nil
}

var workerURL = os.Getenv("COIN_WORKER_URL")

const eligible = `telegram_id IS NOT NULL AND telegram_verified_at IS NOT NULL
 AND telegram_id_token IS NULL AND pending_telegram_id IS NULL
 AND is_banned=0 AND sign_up_token IS NULL`

const recipientSQL = `SELECT telegram_id FROM users WHERE ` + eligible +
	` AND JSON_CONTAINS(coins_list, JSON_QUOTE(?))`

func schedulePredictions() {
	runTimer(predictionInterval(), nil)
}

func predictionInterval() time.Duration {
	if os.Getenv("COIN_TEST_TIMER") == "1" {
		return time.Minute
	}
	return 24 * time.Hour
}

func runTimer(interval time.Duration, stop <-chan struct{}) {
	log.Printf("timer_started interval=%s", interval)
	ticks := time.NewTicker(interval)
	defer ticks.Stop()
	for {
		select {
		case <-stop:
			return
		case tick := <-ticks.C:
			// A previous cycle can outlast the interval. Discard a queued tick on stop.
			select {
			case <-stop:
				return
			default:
			}
			log.Printf("timer_tick=%s", tick.UTC().Format(time.RFC3339Nano))
			delivered := runPredictionCycle()
			log.Printf("timer_complete deliveries=%d", delivered)
			if delivered > 0 && os.Getenv("COIN_TEST_TIMER") == "1" {
				log.Print("demo_timer_stopped")
				return
			}
		}
	}
}

func runPredictionCycle() (delivered int) {
	rows, err := db.Query(`SELECT DISTINCT symbol FROM coin_prices
        WHERE EXISTS (SELECT 1 FROM users WHERE ` + eligible +
		` AND JSON_CONTAINS(coins_list,JSON_QUOTE(coin_prices.symbol))) ORDER BY symbol`)
	if err != nil {
		log.Print(err)
		return
	}
	defer rows.Close()
	var symbols []string
	for rows.Next() {
		var symbol string
		if rows.Scan(&symbol) == nil {
			symbols = append(symbols, symbol)
		}
	}
	if rows.Err() != nil {
		return
	}
	for _, symbol := range symbols {
		prediction, err := predictPrice(symbol)
		if err != nil {
			log.Print("forecast_failed")
			continue
		}
		users, err := db.Query(recipientSQL, symbol)
		if err != nil {
			log.Print(err)
			continue
		}
		var ids []int64
		for users.Next() {
			var encoded string
			if users.Scan(&encoded) != nil {
				continue
			}
			id, e := strconv.ParseInt(caesarDecrypt(encoded, shift), 10, 64)
			if e == nil && id > 0 && allowedChat(id) {
				ids = append(ids, id)
			}
		}
		users.Close()
		for _, id := range ids {
			text := "AI Прогноз\n" + prediction
			if os.Getenv("COIN_TEST_TIMER") == "1" {
				text = "Тест таймера · учебные данные\n" + text
			}
			msg, err := bot.Send(tgbotapi.NewMessage(id, text))
			if err != nil {
				log.Print("telegram_send_failed")
				continue
			}
			delivered++
			log.Printf("timer_delivery symbol=%s message_id=%d", symbol, msg.MessageID)
			time.Sleep(500 * time.Millisecond)
		}
	}
	return delivered
}

func saveCoinHandler(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Symbol string `json:"symbol"`
	}

	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil || requestData.Symbol == "" {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] == nil || session.Values["authenticated"] == false {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userLogin := session.Values["userLogin"].(string)
	userLogin = Encrypt(userLogin, shift)

	var coinsJSON []byte
	err = db.QueryRow("SELECT coins_list FROM users WHERE login = ?", userLogin).Scan(&coinsJSON)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	var coinsList []string
	if len(coinsJSON) > 0 {
		json.Unmarshal(coinsJSON, &coinsList)
	}

	exists := false
	for _, c := range coinsList {
		if c == requestData.Symbol {
			exists = true
			break
		}
	}

	if !exists {
		coinsList = append(coinsList, requestData.Symbol)
		newJSON, _ := json.Marshal(coinsList)
		_, err = db.Exec("UPDATE users SET coins_list = ? WHERE login = ?", string(newJSON), userLogin)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Coin saved successfully"})
}

func removeCoinHandler(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Symbol string `json:"symbol"`
	}

	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil || requestData.Symbol == "" {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	session, err := store.Get(r, "session-name")
	if err != nil || session.Values["authenticated"] == nil || session.Values["authenticated"] == false {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userLogin := session.Values["userLogin"].(string)
	userLogin = Encrypt(userLogin, shift)

	var coinsJSON []byte
	err = db.QueryRow("SELECT coins_list FROM users WHERE login = ?", userLogin).Scan(&coinsJSON)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	var coinsList []string
	if len(coinsJSON) > 0 {
		json.Unmarshal(coinsJSON, &coinsList)
	}

	var newList []string
	for _, c := range coinsList {
		if c != requestData.Symbol {
			newList = append(newList, c)
		}
	}
	if newList == nil {
		newList = []string{}
	}

	newJSON, _ := json.Marshal(newList)
	_, err = db.Exec("UPDATE users SET coins_list = ? WHERE login = ?", string(newJSON), userLogin)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Coin removed successfully"})
}
