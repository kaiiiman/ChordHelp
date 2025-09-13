package process

import (
	"encoding/json"
	"fmt"
	"github/kaiiiman/ChordHelp/internal/domain"
	"log"
	"os"
)

var allChords []string

func AddChord(tune *domain.Key) error {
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
				fmt.Printf("\nУдалили аккорды %s", last)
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
				g := domain.TypeCh
				SaveTypeCh(g)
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
