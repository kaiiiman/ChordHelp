package process

import (
	"encoding/json"
	"os"
)

type JsonRumsCh struct {
	RumsCh []string
}

func RumsChSave() *JsonRumsCh {
	return &JsonRumsCh{RumsCh: []string{}}
}

func (j *JsonRumsCh) RumsChSave(i []string) error {
	file, err := os.Create("data_RumsCh.json")
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(i)
	if err != nil {
		return err
	}
	return nil
}
func (j *JsonRumsCh) RumsChLoad() error {
	file, err := os.Open("data_Rumsds.json")
	if err != nil {
		return err
	}
	defer file.Close()

	var loadJs string
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&loadJs)
	if err != nil {
		return err
	}
	return err
}
