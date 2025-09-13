package tgbot

import (
	"encoding/json"
	"github/kaiiiman/ChordHelp/adapter"
	"net/http"
)

//Http api adapter

type APIAdapter struct {
	handler *adapter.MessageHandler //Общий обработчик сообщений
	server  *http.Server
}

func NewAPIAdapter(handler *adapter.MessageHandler) *APIAdapter {
	return &APIAdapter{
		handler: handler, // Сохроняет обработчик
	}
}

func (a *APIAdapter) Start() error {
	mux := http.NewServeMux()                        // создает роутер
	mux.HandleFunc("/api/process", a.processHandler) // add обработчик

	a.server = &http.Server{
		Addr:    "8080", // Порт
		Handler: mux,    // наш роутер
	}
	return a.server.ListenAndServe()
}

func (a *APIAdapter) processHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Input string `json: input` // Структура для парсинга json
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest) // ошибка парсинга
		return
	}

	// Важное место
	response := a.handler.ProcessInput(request.Input) // Ваш логин

	w.Header().Set("Content-Type", "application/json") // Установка загаловка
	json.NewEncoder(w).Encode(map[string]string{       //Отправляем json ответ
		"response": response,
	})
}
func (a *APIAdapter) Stop() error {
	return a.server.Close() // Останавливаем HTTP сервер
}

func (a *APIAdapter) SendResponse(userID string, response string) error {
	return nil
}
