package adapter

// общий интерфейс для всех адаптеров
type MusicAdapter interface {
	Start() error
	Stop() error
	SendResponse(userID string, response string) error
}

// Базовая структура для обработки входящих сообщений
type MessageHandler struct {
	ProccessFunc func(chatID int64, input string) string
}

func (h *MessageHandler) ProcessInput(input string) string {
	if h.ProccessFunc != nil {
		return h.ProccessFunc(0, input)
	}
	return "Обрабтка не настроена"
}
