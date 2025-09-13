package tgbot

import (
	"fmt"
	"github/kaiiiman/ChordHelp/adapter"
	"github/kaiiiman/ChordHelp/internal/domain"
	"sync"

	"log"
	"os"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/joho/godotenv"
)

type Tgbot struct {
	bot          *tgbotapi.BotAPI
	handler      *adapter.MessageHandler //бизнес логика
	StateManager *StateManager           // Ожидание
}

func NewTgbot(token string, handler *adapter.MessageHandler) (*Tgbot, error) {

	// Ищет файл .env и передает данные в переменное окружение
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	bot, err := tgbotapi.NewBotAPI(os.Getenv("BOT_TOKEN"))
	if err != nil {
		log.Panic(err)
	}
	return &Tgbot{
		bot:          bot,
		StateManager: NewStateManager(),
		handler:      handler}, nil
}

func (t *Tgbot) Start() error {
	if t.bot == nil { // ← ДОБАВЬТЕ ПРОВЕРКУ
		log.Println("ERROR: bot is not initialized")
		return nil
	}

	// Читает только последний собщ
	updates, _ := t.bot.GetUpdates(tgbotapi.NewUpdate(0))
	startID := 0
	if len(updates) > 0 {
		startID = updates[len(updates)-1].UpdateID + 1
	}
	// Создаем новый чат
	u := tgbotapi.NewUpdate(startID)       // Cоздаем канал обновы
	u.Timeout = 60                         //таймаут 60 сек
	updatesChan := t.bot.GetUpdatesChan(u) //Получаем канал сообщений

	for update := range updatesChan {
		if update.Message != nil {
			t.HandleMessage(update.Message, update.Message.Chat.ID, update.Message.Text)
			continue
		} else if update.CallbackQuery != nil {
			t.HandleCallBack(update.CallbackQuery, update.CallbackQuery.Message.Chat.ID, update.CallbackQuery.Data)
			continue
		}
		// Core наша логика
		response := t.handler.ProcessInput(update.Message.Text)                 // наша логика
		t.SendResponse(strconv.FormatInt(update.Message.Chat.ID, 10), response) //отправляем ответ
	}

	//update.Message.Text - текст от пользователя
	//t.handler.ProcessInput() - ваша функция обработки (аккорды, ноты и т.д.)
	return nil
}

func (t *Tgbot) SendResponse(userID string, respose string) error {
	chatID, err := strconv.ParseInt(userID, 10, 64) // Преобразуем id в числа
	if err != nil {
		return err
	}

	msg := tgbotapi.NewMessage(chatID, respose) // Создаем сообщение
	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	_, err = t.bot.Send(msg) // отправка сообщение
	return err
}
func (t *Tgbot) Stop() error {
	return nil
}

// Отправляем сообщение
func (t *Tgbot) SendMessage(chatID int64, s string) {
	msg := tgbotapi.NewMessage(chatID, s)
	t.bot.Send(msg)
}

// Добавляет handler после того как мы подкл tg bot
func (t *Tgbot) SetHandler(h *adapter.MessageHandler) {
	t.handler = h
}

// Тут мы начали внедрять inline
var StartKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("Standart", "st"),
		tgbotapi.NewInlineKeyboardButtonData("free", "fr"),
	),
)

func (t *Tgbot) SendMsgWithButton(chatID int64, text string) {
	k := StartKeyboard
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = k
	t.bot.Send(msg)
}

func (t *Tgbot) HandleCallBack(q *tgbotapi.CallbackQuery, chatID int64, input string) {
	data := q.Data
	var response string
	switch strings.HasPrefix(data, "st") {
	case true: // Песня
		t.StateManager.SetState(chatID, "waitingForSong")
		response = `Напишите название песни: `
		t.SendMessage(chatID, response)
	}
}

// Сохроняем все ответы клианта для вывода в конце
type DbAboutSong struct {
	Name   string
	Form   string
	Tone   string
	Chords string
}

func (s *DbAboutSong) SetNameSong(n string) {
	s.Name = n
}
func (s *DbAboutSong) SetFormSong(f string) {
	s.Form = f
}
func (s *DbAboutSong) SetToneSong(t string) {
	s.Tone = t
}
func (s *DbAboutSong) SetChordsSong(c string) {
	s.Chords = c
}

var Gamma []string

const (
	I = "Интро"
	K = "Куплет"
	П = "Припев"
	Б = "Бридж"
	O = "Завершение"
	S = "Соло"
)

type Form struct {
	I []string
	K []string
	П []string
	Б []string
	O []string
	S []string
}

var globalForm = &Form{
	I: []string{},
	K: []string{},
	П: []string{},
	Б: []string{},
	O: []string{},
	S: []string{},
}

func Forms() *Form {
	return globalForm
}

// Создаем reply
func GetKeyboarForFunc() tgbotapi.ReplyKeyboardMarkup {
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(I)),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(K)),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(П)),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(Б)),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(S)),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(O)),
	)
	// После выбора исчезнет поле выбора
	keyboard.OneTimeKeyboard = true
	keyboard.ResizeKeyboard = true
	return keyboard
}
func (t *Tgbot) HideKeyboard(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	t.bot.Send(msg)
}
func (t *Tgbot) GetTextKeyForm(chatID int64) {
	msg := tgbotapi.NewMessage(chatID, `Отлично переходим к следуещей форме:`)
	msg.ReplyMarkup = GetKeyboarForFunc()
	t.bot.Send(msg)
}

var (
	RumK []string
	RumP []string
	RumB []string
	RumI []string
	RumO []string
	RumS []string
)
var Tones *domain.Key

// Создаем сессию
var userSessions = make(map[int64]*DbAboutSong)

func (t *Tgbot) HandleMessage(msg *tgbotapi.Message, chatID int64, input string) {
	// Получаем или создаем сессий
	dbSong, exists := userSessions[chatID]
	if !exists {
		dbSong = &DbAboutSong{}
		userSessions[chatID] = dbSong
	}

	input = strings.TrimSpace(input)
	if state, exists := t.StateManager.GetState(chatID); exists {
		switch state {
		case "waitingForSong":
			t.StateManager.SetState(chatID, "waitingForJanr")
			dbSong.SetNameSong(input)
			t.SendMessage(chatID, "Напишите жанр: ")
			// Пользователь прислал название песни
		case "waitingForJanr":
			t.StateManager.SetState(chatID, "waitingForTone")
			dbSong.SetFormSong(input)
			t.SendMessage(chatID, `Напишите тональность: `)

		case "waitingForTone":
			t.StateManager.SetState(chatID, "waitingForChords")
			dbSong.SetToneSong(input)
			Gamma1, err := GetGamma(input)
			if err != nil {
				t.SendMessage(chatID, "Напишите тональность правильно")
				return
			} else {
				G := strings.Fields(Gamma1)
				Gamma = G
				msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Выбери форму и напиши ему аккодры: \nГамма: %s", Gamma))
				msg.ReplyMarkup = GetKeyboarForFunc()
				t.bot.Send(msg)
			}

		case "waitingForChords":
			T := domain.NewKey(dbSong.Tone)
			Tones = T
			switch input {
			case I:
				t.StateManager.SetState(chatID, "waitIntro")
				t.SendMessage(chatID, `Напиши аккорды Интро`)
			case K:
				t.StateManager.SetState(chatID, "waitKuplet")
				t.SendMessage(chatID, `Напиши аккорды куплета`)
				return
			case П:
				t.StateManager.SetState(chatID, "waitPripev")
				t.SendMessage(chatID, `Напиши аккорды припева`)
				return
			case Б:
				t.StateManager.SetState(chatID, "waitBrigsh")
				t.SendMessage(chatID, `Напиши аккорды Бридж`)
				return
			case S:
				t.StateManager.SetState(chatID, "waitSolo")
				t.SendMessage(chatID, `Напиши аккорды Бридж`)
			case O:
				t.StateManager.SetState(chatID, "waitOutro")
				t.SendMessage(chatID, `Напиши аккорды Завершение`)
			}
		case "waitIntro":
			T := domain.NewKey(dbSong.Tone)
			Ch, Rum, err := GetChords(chatID, input, T)
			if err != nil {
				t.SendMessage(chatID, `Ошибка родни`)
				t.SendMessage(chatID, `Напиши еще раз`)
				return
			} else if input == "stop" {
				t.StateManager.SetState(chatID, "waitingStop")
			}
			i := strings.Fields(Ch)
			RumI = strings.Fields(Rum)
			r := strings.Join(RumI, " |")
			Forms().I = i
			t.SendMessage(chatID, fmt.Sprintf("Интро: %s", r))
			t.StateManager.SetState(chatID, "waitingForChords")
			t.GetTextKeyForm(chatID)
		case "waitKuplet":
			T := domain.NewKey(dbSong.Tone)
			Ch, Rum, err := GetChords(chatID, input, T)
			if err != nil {
				t.SendMessage(chatID, `Ошибка родни`)
				t.SendMessage(chatID, `Напиши еще раз`)
				return
			}
			i := strings.Fields(Ch)
			RumK = strings.Fields(Rum)
			r := strings.Join(RumK, " |")
			Forms().K = i
			t.SendMessage(chatID, fmt.Sprintf("Куплет: %s", r))
			t.StateManager.SetState(chatID, "waitingForChords")
			t.GetTextKeyForm(chatID)
		case "waitPripev":
			T := domain.NewKey(dbSong.Tone)
			Ch, Rum, err := GetChords(chatID, input, T)
			if err != nil {
				t.SendMessage(chatID, `Ошибка родни`)
				t.SendMessage(chatID, `Напиши еще раз`)
				return
			}
			i := strings.Fields(Ch)
			RumP = strings.Fields(Rum)
			r := strings.Join(RumP, " |")
			Forms().П = i
			t.SendMessage(chatID, fmt.Sprintf("Припев: %s", r))
			t.StateManager.SetState(chatID, "waitingForChords")
			t.GetTextKeyForm(chatID)

		case "waitBrigsh":
			T := Tones
			Ch, Rum, err := GetChords(chatID, input, T)
			if err != nil {
				t.SendMessage(chatID, `Ошибка родни`)
				t.SendMessage(chatID, `Напиши еще раз`)
				return
			}
			i := strings.Fields(Ch)
			RumB = strings.Fields(Rum)
			r := strings.Join(RumB, " |")
			Forms().Б = i
			t.SendMessage(chatID, fmt.Sprintf("Бридж: %s", r))
			t.StateManager.SetState(chatID, "waitingForChords")
			t.GetTextKeyForm(chatID)
		case "waitSolo":
			T := domain.NewKey(dbSong.Tone)
			Ch, Rum, err := GetChords(chatID, input, T)
			if err != nil {
				t.SendMessage(chatID, `Ошибка родни`)
				t.SendMessage(chatID, `Напиши еще раз`)
				return
			}
			i := strings.Fields(Ch)
			RumS = strings.Fields(Rum)
			r := strings.Join(RumS, " |")
			Forms().S = i
			t.SendMessage(chatID, fmt.Sprintf("Соло: %s", r))
			t.StateManager.SetState(chatID, "waitingForChords")

		case "waitOutro":
			T := domain.NewKey(dbSong.Tone)
			Ch, Rum, err := GetChords(chatID, input, T)
			if err != nil {
				t.SendMessage(chatID, `Ошибка родни`)
				t.SendMessage(chatID, `Напиши еще раз`)
				return
			}
			i := strings.Fields(Ch)
			RumO = strings.Fields(Rum)
			r := strings.Join(RumO, " |")
			Forms().O = i
			t.SendMessage(chatID, fmt.Sprintf("Завершение: %s", r))
			t.StateManager.SetState(chatID, "waitingEnd")

		case "waitingEnd":
			Ga := strings.Join(Gamma, " ")
			Int := strings.Join(Forms().I, " |")
			Kup := strings.Join(Forms().K, " |")
			Pri := strings.Join(Forms().П, " |")
			Sol := strings.Join(Forms().S, " |")
			Bri := strings.Join(Forms().Б, " |")
			Out := strings.Join(Forms().O, " |")
			Allinfo := GetSongInfo(dbSong.Name, dbSong.Tone, dbSong.Form, Ga)
			var formToSend []string

			if Int != "" {
				formToSend = append(formToSend, fmt.Sprintf("Интро:\n%s", Int))
			}
			if Kup != "" {
				formToSend = append(formToSend, fmt.Sprintf("Куплет:\n%s", Kup))
			}
			if Pri != "" {
				formToSend = append(formToSend, fmt.Sprintf("Припев:\n%s", Pri))
			}
			if Bri != "" {
				formToSend = append(formToSend, fmt.Sprintf("Бридж:\n%s", Bri))
			}
			if Sol != "" {
				formToSend = append(formToSend, fmt.Sprintf("Соло:\n%s", Sol))
			}
			if Out != "" {
				formToSend = append(formToSend, fmt.Sprintf("Завершение:\n%s", Out))
			}
			//Если есть непустые формы - отправляем их все вместе
			if len(formToSend) > 0 {
				allForm := strings.Join(formToSend, "\n")
				//	t.SendMessage(chatID, fmt.Sprintf("%s\n%s", Allinfo, allForm))

				// Для гармоний
				RumIntro := strings.Join(RumI, " |")
				RumKuplet := strings.Join(RumK, " |")
				RumPripev := strings.Join(RumP, " |")
				RumBri := strings.Join(RumB, " |")
				RumSolo := strings.Join(RumS, " |")
				RumOutro := strings.Join(RumO, " |")

				var formHarmony []string
				if RumIntro != "" {
					formHarmony = append(formHarmony, fmt.Sprintf("Интро:\n%s", RumIntro))
				}
				if RumKuplet != "" {
					formHarmony = append(formHarmony, fmt.Sprintf("Куплет:\n%s", RumKuplet))
				}
				if RumPripev != "" {
					formHarmony = append(formHarmony, fmt.Sprintf("Припев:\n%s", RumPripev))
				}
				if RumBri != "" {
					formHarmony = append(formHarmony, fmt.Sprintf("Бридж:\n%s", RumBri))
				}
				if RumSolo != "" {
					formHarmony = append(formHarmony, fmt.Sprintf("Соло:\n%s", RumSolo))
				}
				if RumOutro != "" {
					formHarmony = append(formHarmony, fmt.Sprintf("Завершение:\n%s", RumOutro))
				}

				if len(formHarmony) > 0 {
					allHarmony := strings.Join(formHarmony, "\n")
					t.SendMessage(chatID, fmt.Sprintf("%s\n%s\n\nГармония ступенями:\n%s", Allinfo, allForm, allHarmony))
				}
				t.StateManager.ClearState(chatID)
			}
		}
	}
	if input == "start" {
		t.HideKeyboard(chatID, "")
		r := GetWelcomeMessage()
		msgs := tgbotapi.NewMessage(msg.Chat.ID, r)
		msgs.ReplyMarkup = StartKeyboard
		t.bot.Send(msgs)
		return
	}
	if input == "stop" {
		t.StateManager.ClearState(chatID)
		msg := tgbotapi.NewMessage(chatID, "Команда отменена")
		t.bot.Send(msg)
		return
	}
	if input == "end" {
		t.StateManager.SetState(chatID, "waitingEnd")
		return
	}
	if input != "" {
		t.SendMessage(chatID, "Напишите команду start")
		return
	}
	/* else if input == "назад" {
		prevState := t.StateManager.GetPreviousState(chatID)
		t.StateManager.SetState(chatID, prevState)
		t.SendMessage(chatID, "Возвращаемся...")
		return
	}*/
}

// Состояние ожидание
type StateManager struct {
	states *sync.Map // мап
	data   *sync.Map
}

func NewStateManager() *StateManager {
	return &StateManager{
		states: &sync.Map{}, // ← Инициализация!
		data:   &sync.Map{}, // Временная память
	}
}
func (sm *StateManager) SetState(chatID int64, state string) {
	sm.states.Store(chatID, state)
}
func (sm *StateManager) GetState(chatID int64) (string, bool) {
	val, ok := sm.states.Load(chatID)
	if !ok {
		return "", false
	}
	return val.(string), true
}
func (sm *StateManager) ClearState(chatID int64) {
	sm.states.Delete(chatID)
}
func (sm *StateManager) SetData(chatID int64, key, state string) {
	sm.states.Store(fmt.Sprintf("%d_%s", chatID, key), state)
}
func (sm *StateManager) GetData(chatID int64, key string) (string, bool) {
	val, ok := sm.data.Load(fmt.Sprintf("%d_%s", chatID, key))
	if !ok {
		return "", false
	}
	return val.(string), true
}
