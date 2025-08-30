package menu

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"github/kaiiiman/ChordHelp/theory"
	"log"
	"os"
	"strings"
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

	// R := RumsChSave()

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
				//allChords2 = allChords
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
	chords := strings.Split(input, " ") // Пробел между вводами//
	allChords = append(allChords, chords...)
	return chords

}

// outputBuf.WriteString(input)
// return strings.Split(input, " ")

func YesorNo() bool {
	fmt.Println("Вы хотите добавить еще аккорд ? (y/n): ")
	var confirm string
	fmt.Scan(&confirm)
	if strings.ToLower(confirm) == "y" {
		fmt.Println("Добовление аккорда продолжается...")
		return true
	} else {

		fmt.Printf("Итоговый список аккордов:%s", resultSlice())

	}
	return false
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
