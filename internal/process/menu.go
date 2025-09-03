package process

import (
	"fmt"
	"github/kaiiiman/ChordHelp/internal/domain"
	"strings"
	"unicode"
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
			if strings.Contains(Ans, "m") {
				runes[1] = unicode.ToLower(runes[1])
			}
			Ans = string(runes)

		} // Тут ищет тональность
		Keys := domain.NewKey(Ans)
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
