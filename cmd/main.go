package main

import (
	"bytes"
	"fmt"
	"github/kaiiiman/ChordHelp/adapter"
	"github/kaiiiman/ChordHelp/adapter/tgbot"
	"log"
	"strings"
)

var userStates = make(map[int64]string)
var waitingForChors = make(map[int64]bool)
var buf bytes.Buffer

func main() {

	handler := &adapter.MessageHandler{
		// Тут процесс в тг
		ProccessFunc: func(chatID int64, input string) string {
			input = strings.TrimSpace(input)
			return `Не понимаю команду. Напишите /start`
		},
	}




	// Запускаем Telegram бота
	tgBot, err := tgbot.NewTgbot("BOT_TOKEN", handler)
	if err != nil {
		log.Fatal("Ошибка бота:", err)
	}

	fmt.Println("✅ Ваша механика подключена к боту!")
	fmt.Println("   Тональности → process.GenerateScale()")
	fmt.Println("   Аккорды → process.ConvertToRoman()")
	// 4. Запуск
	go tgBot.Start()

	fmt.Println("\n🛑 Для остановки нажмите Ctrl+C")
	select {}
}
