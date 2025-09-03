package process

import (
	"encoding/json"
	"fmt"
	"github/kaiiiman/ChordHelp/internal/domain"
	"log"
	"os"
)

func RumResult() { //  импорт тип аккорда
	// Если мы нажмем n то у нас переход будет сюда и добавить конечные изменение списка аккорда ты
	g := domain.TypeCh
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
		fmt.Printf("%s%v", domain.ToRoman(i), TypeChAll[i]) // соединил тип с остальным частями аккорда
	}
	fmt.Print("]")
}
