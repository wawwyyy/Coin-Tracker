package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

func geminiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var reqBody RequestBody
	err := json.NewDecoder(r.Body).Decode(&reqBody)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	instructions := "Помоги разобраться в функциях CoinTracker. Отвечай кратко и явно указывай, если данных недостаточно."

	geminiURL := "http://friday-assistant.ru/generate"

	prompt := fmt.Sprintf(
		"%s\nВот запрос от пользователя: %s\nВот история сообщений: %s",
		instructions,
		reqBody.Input,
		joinHistory(reqBody.History),
	)

	requestData := map[string]interface{}{
		"prompt": prompt,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		http.Error(w, "Error marshalling request", http.StatusInternalServerError)
		return
	}

	resp, err := http.Post(geminiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		http.Error(w, "Error contacting Gemini server", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Error reading response", http.StatusInternalServerError)
		return
	}

	if resp.StatusCode != http.StatusOK {
		var geminiResp GeminiResponse
		json.Unmarshal(body, &geminiResp)
		http.Error(w, fmt.Sprintf("Gemini error: %s", geminiResp.Error), resp.StatusCode)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}
