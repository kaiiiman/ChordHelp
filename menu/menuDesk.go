package menu

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github/kaiiiman/ChordHelp/theory"
	"log"
	"os"
	"strings"
	"unicode"
)

var allChords []string
var (
	buf       bytes.Buffer    // Основной буфер для хранание
	outputBuf strings.Builder // Буфер для форматирование вывода
)

func GetFormatting() string { return outputBuf.String() }
func Menu() error {
	fmt.Println("Я помощник для музыканта \nДелаю шаблон песни")
	var Ans string
	for {
		fmt.Println("Напишите тональность: ")
		_, err := fmt.Scan(&Ans)
		// Добавиль редактор чтобы не было ошибок при заглавных букв
		if len(Ans) > 0 {
			runes := []rune(Ans)
			runes[0] = unicode.ToUpper(runes[0])
			runes[1] = unicode.ToLower(runes[1])
			Ans = string(runes)

		}
		Keys := theory.NewKey(Ans)
		if err != nil {
			return err
		}

		errs, G := Keys.Gamma()
		if errs != nil {
			fmt.Printf("Ошибка: Вам нужно написать тональность\nПопробуйте снова.\n")
			continue
		} else {
			fmt.Println(G)
		}
		AddChord(Keys)
		break

	}

	return nil
}

// Тут уже начинается добовление аккорда
var allChords2 []string

func process(s string) (string, error) {
	if s == "err" {
		return "", errors.New("ошибка обработки")
	}
	return s + "_ok", nil
}

func AddChord(tune *theory.Key) error {
	fmt.Print("Напишите последовательнсоть аккорды чтобы я конвертировал их в римские цифры: ")

	for {
		ReadInputString(&buf)
		for {
			fmt.Println("\nНапиши последовательность аккорда:")
			err := tune.FindindexCh(ReadInputString(&buf)...)
			if err != nil {

				fmt.Printf("Ошибка! Акорд не верный")
				allChords = allChords[:len(allChords)-1]
				last := allChords[len(allChords)-1]
				fmt.Printf("Удалили аккорды %s", last)
				continue
			}
			break

		}
		//fmt.Println("\nВсе аккорды:", strings.Join(allChords, " "))

		ex := YesorNo()
		switch !ex {
		case false:
			{
				// Локальная сохроняем процесс при добавлений
				g := theory.TypeCh
				saveTypeCh(g)
				// Json save
				data, err := os.ReadFile("data.json")
				if err != nil {
					log.Fatal(err)
				}
				var config []int // cofig сосуд для индексов
				err = json.Unmarshal(data, &config)
				saveConf(config)
				if err != nil {
					log.Fatal(err)
				}
				continue
			}
		case true:

			{
				//D := append(allChords2, allChords...)
				//fmt.Println("\nВсе аккорды:", strings.Join(D, " "))
				break

			}
		}
		break

	}
	return nil
}

func ReadInputString(buf *bytes.Buffer) []string {

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	} else {
		buf.WriteString(input)
	}
	input = strings.TrimSpace(input)
	chords := strings.Split(input, " ") // Пробел между вводами/
	allChords = append(allChords, chords...)
	return chords

}

// outputBuf.WriteString(input)
// return strings.Split(input, " ")
var TypeChAll []string
var ConfigAll []int // cofig сосуд для индексов
func saveConf(conf []int) {
	for i := range conf {
		ConfigAll = append(ConfigAll, i)

	}
}
func saveTypeCh(t []string) {
	for _, i := range t {
		TypeChAll = append(TypeChAll, i)
	}
}
func YesorNo() bool {
	fmt.Println("Вы хотите добавить еще аккорд ? (y/n): ")
	var confirm string
	fmt.Scan(&confirm)
	if strings.ToLower(confirm) == "y" {
		fmt.Println("Добовление аккорда продолжается...")

		return true
	} else {
		fmt.Printf("Итоговый список аккордов:%s\n", resultSlice())
		RumResult()

	}
	return false
}
func RumResult() { //  импорт тип аккорда
	// Если мы нажмем n то у нас переход будет сюда и добавить конечные изменение списка аккорда ты
	g := theory.TypeCh
	saveTypeCh(g)
	// Json save
	data, err := os.ReadFile("data.json") // data - мы внедряем индексы json в var
	if err != nil {
		log.Fatal(err)
		//allChords2 = allChords
	}
	var config []int // cofig сосуд для индексов
	err = json.Unmarshal(data, &config)
	saveConf(config)

	if err != nil {
		log.Fatal(err)
		//allChords2 = allChords
	}
	// Тут уже дизайн вывода
	fmt.Print("[")
	for i, _ := range ConfigAll {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("%s%v", theory.ToRoman(i), TypeChAll[i]) // соединил тип с остальным частями аккорда
	}
	fmt.Print("]")
}

// При удаление не будет неровностей. Сделали шаблонно
func resultSlice() []string {
	// Создаем новый слайс без пустых и пробельных элементов
	result := make([]string, 0)
	for _, item := range allChords {

		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result

}
