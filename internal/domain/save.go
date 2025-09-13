package domain

import (
	"encoding/json"
	"os"
)

type SaveSteps struct {
	Save     map[string][]int
	SaveType map[string][]string
}

// фабричные методы domain
func BaseSteps() *SaveSteps {
	return &SaveSteps{Save: make(map[string][]int), SaveType: make(map[string][]string)}
}

// Внедрение зависимостей (Dependency Injection)
func (s *SaveSteps) Saves(sv []int, st []string) error {
	file, err := os.Create("data.json")
	checkEr(err)
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(sv)
	//err = encoder.Encode(st)
	checkEr(err)
	//fmt.Println("\nМапа сохранена в файл data.json")
	return nil
}

func (s *SaveSteps) Load() (error, []int, []string) {
	file, err := os.Open("data.json")
	if err != nil {
		return err, nil, nil
	}
	defer file.Close()


	var loadedData []int
	var Types []string
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&loadedData)
	checkEr(err)
	err = decoder.Decode(&Types)
	checkEr(err)
	//	fmt.Printf("\nЗагруженная мапа из файла:%d", loadedData)
	return nil, loadedData, Types
}

func checkEr(e error) error {
	if e != nil {
		return e
	}
	return e
}
