package tgbot

import (
	"fmt"
	"github/kaiiiman/ChordHelp/internal/domain"
	"strings"
	"unicode"
)

func GetGamma(in string) (string, error) {
	if len(in) > 0 {
		runes := []rune(in)
		runes[0] = unicode.ToUpper(runes[0])
		if strings.Contains(in, "M") {
			runes[0] = unicode.ToUpper(runes[0])
			runes[1] = unicode.ToLower(runes[1])
			in = string(runes)
		} else if strings.Contains(in, "m") {
			runes[0] = unicode.ToUpper(runes[0])
			runes[1] = unicode.ToLower(runes[1])
			in = string(runes)
		}
	}
	Keys := domain.NewKey(in)
	err, gamma := Keys.Gamma()
	if err != nil {
		return "Ошибка: Вам нужно написать тональность. Am, Cm", err
	}
	var inputGamma []string
	for _, inG := range gamma {
		inputGamma = append(inputGamma, string(inG))
	}
	inptGamma := strings.Join(inputGamma, " ")
	return inptGamma, nil
}

func GetWelcomeMessage() string {
	return `👋 Привет! Я твой музыкальный гид 

Выберите что вас интересует:
Standart: Будем польностю делать шаблон для репертуара
Free: Только конвертация аккордов и смена тонов 
Или просто напишите тональность (C, Dm, G#) чтобы начать!`

}

var AllChords []string
var userChords = make(map[int64][]string)

func GetChords(chatID int64, in string, t *domain.Key) (string, string, error) { // Если возвращает только error значить он уже сохронил внутри себя
	chords := ProcessTgMsg(in)
	userChords[chatID] = chords

	err := t.FindindexCh(chords...)
	if err != nil {
		userChords[chatID] = []string{}
		fmt.Printf("Удалили аккорд")
		return "", "", err
	}
	Cs := EditingChords(chords)
	C := strings.Join(Cs, " ")
	Ru := RumCh(chords, t)
	R := strings.Join(Ru, " ")
	return C, R, nil // fmt.Sprintf("\nRums: %s", R), nil
}
func RumCh(s []string, key *domain.Key) []string {
	//g := domain.TypeCh
	err, gamma := key.Gamma()
	if err != nil {
		return nil
	}

	result := make([]string, 0)
	//process.SaveTypeCh(g)
	for _, chord := range s {
		index := -1
		var baseNote string
		for i, gammaCh := range gamma {
			gammaStr := string(gammaCh)
			if strings.HasPrefix(chord, gammaStr) {
				index = i
				baseNote = gammaStr
				break
			}
		}
		if index == -1 {
			result = append(result, chord)
			continue
		}
		chordT := strings.TrimPrefix(chord, baseNote)
		roman := domain.ToRoman(index)
		comb := roman + chordT
		result = append(result, comb)
		//roman := domain.ToRoman(i)
		//combine := fmt.Sprintf("%s%s", roman, g[i])
		//result = append(result, combine)
	}
	return result

}

// Ищет тональность
func Key(in string) *domain.Key {
	tune := domain.NewKey(in)
	return tune
}

// Создали Отдельно для каждого клиента. Чтобы при новых аккордах удалял старые
type UserChordStorage struct {
	userChords map[int64][]string // chatID аккорд
}

func (usr *UserChordStorage) ProcessUserMessage(chatID int64, in string) []string {
	//delete old chords for this user
	usr.userChords[chatID] = []string{}

	chords := strings.Fields(in)
	usr.userChords[chatID] = chords
	return chords
}

// Функция для получения аккордов пользователя
func GetUserChords(chatID int64) []string {
	return userChords[chatID]
}

// Сделали обработок сообщений для аккордов
func ProcessTgMsg(in string) []string {
	/*	AllChords = []string{}
		chords := strings.Fields(in)
		AllChords = append(AllChords, chords...)*/
	return strings.Fields(in)
}

// Показывает результат аккордов
func EditingChords(inputChords []string) []string {
	// Создаем новый слайс без пустых и пробельных элементов
	result := make([]string, 0)
	for _, item := range inputChords {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func DeleteMsg(in string, p string) string {
	tonality := strings.TrimPrefix(in, p)
	tonality = strings.TrimSpace(tonality)
	return tonality
}

func GetSongInfo(n, t, j, g string) string {
	//return fmt.Sprintf("Песня: %s\nТональнсть: %s(%s)\nЖанр: %s\nIntro:\n%s\nКуплет:\n%s\nПрипев\n%s\nБридж\n%s\nЗавершение\n%s\n", n, t, g, f, i, k, p, b, o)

	return fmt.Sprintf("Песня: %s\nТональнсть: %s(%s)\nЖанр: %s", n, t, g, j)
}
