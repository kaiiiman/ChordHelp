package theory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

var TypeCh []string

type Key struct {
	Tonica string
	Note   []Notes
}
type Notes string

var (
	ErrorCh = errors.New("Аккорд не найден")
)

const (
	A  Notes = "A"
	As       = "A#"
	Bb       = "Bb"
	B        = "B"
	C        = "C"
	Cs       = "C#"
	Db       = "Db"
	D        = "D"
	Ds       = "D#"
	Eb       = "Eb"
	E        = "E"
	F        = "F"
	Fs       = "F#"
	G        = "G"
	Gs       = "G#"
	Ab       = "Ab"
)

type KeyBD struct {
	g map[string][]Notes
}

func NewKey(ton string) *Key {
	return &Key{
		Tonica: ton,
	}
}

type SaveSteps struct {
	Save     map[string][]int
	SaveType map[string][]string
}

func (k *Key) Gamma() (error, []Notes) {
	T := k.Tonica

	ks := KeyBD{
		g: make(map[string][]Notes),
	}
	ks.g["A"] = []Notes{A, B, Cs, D, E, Fs, Gs}
	ks.g["Am"] = []Notes{A, B, C, D, E, F, G}
	ks.g["B"] = []Notes{B, Cs, Ds, E, Fs, Gs, As}
	ks.g["Bm"] = []Notes{B, Cs, D, E, Fs, G, A}
	ks.g["C"] = []Notes{C, D, E, F, G, A, B}
	ks.g["Cm"] = []Notes{C, D, Eb, F, G, Ab, Bb}
	ks.g["D"] = []Notes{D, E, Fs, Gs, A, B, Cs}
	ks.g["Dm"] = []Notes{D, E, F, G, A, Bb, C}
	ks.g["E"] = []Notes{E, Fs, Gs, A, B, Cs, Ds}
	ks.g["Em"] = []Notes{E, Fs, G, A, B, C, D}
	ks.g["F"] = []Notes{F, G, A, Bb, C, D, E}
	ks.g["G"] = []Notes{G, A, B, Cs, D, E, Fs}
	ks.g["Gm"] = []Notes{G, A, Bb, C, D, Eb, F}
	_, exist := ks.g[T]
	if exist != true {
		return errors.New("Ошибка"), nil
	}

	//fmt.Println(ks.g[T])

	return nil, ks.g[T]
}
func (k *Key) FindindexCh(ch ...string) error {
	_, inG := k.Gamma()
	var IndexChord []int // для сохронений индексов
	IndxCh := BaseSteps()
	// конвертация стринг -> Notes
	var slNote []Notes
	for _, s := range ch {
		slNote = append(slNote, Notes(s))

	}
	for i, _ := range slNote {
		switch i { // Если тут индексы по порядку то он будет всех проверять
		case 0:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[0]), "#") || strings.Contains(string(slNote[0]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[0])[:2])
				rest := string([]rune(slNote[0])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[0])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[0])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 1:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[1]), "#") || strings.Contains(string(slNote[1]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[1])[:2])
				rest := string([]rune(slNote[1])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[1])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[1])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 2:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[2]), "#") || strings.Contains(string(slNote[2]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[2])[:2])
				rest := string([]rune(slNote[2])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[2])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[2])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 3:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[3]), "#") || strings.Contains(string(slNote[3]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[3])[:2])
				rest := string([]rune(slNote[3])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[3])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[3])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 4:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[4]), "#") || strings.Contains(string(slNote[4]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[4])[:2])
				rest := string([]rune(slNote[4])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[4])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[4])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 5:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[5]), "#") || strings.Contains(string(slNote[5]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[5])[:2])
				rest := string([]rune(slNote[5])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[5])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[5])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 6:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[6]), "#") || strings.Contains(string(slNote[6]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[6])[:2])
				rest := string([]rune(slNote[6])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[6])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[6])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 7:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[7]), "#") || strings.Contains(string(slNote[0]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[7])[:2])
				rest := string([]rune(slNote[7])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[7])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[7])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 8:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[8]), "#") || strings.Contains(string(slNote[8]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[8])[:2])
				rest := string([]rune(slNote[8])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[8])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[8])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 9:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[9]), "#") || strings.Contains(string(slNote[0]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[9])[:2])
				rest := string([]rune(slNote[9])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[9])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[9])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		case 10:
			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
			switch strings.Contains(string(slNote[10]), "#") || strings.Contains(string(slNote[10]), "b") {
			case true:
				firsChar := Notes([]rune(slNote[10])[:2])
				rest := string([]rune(slNote[10])[2:])
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			case false:
				firsChar := Notes([]rune(slNote[10])[0]) // Разделение первой буквы
				rest := string([]rune(slNote[10])[1:])
				// Тут уже поиск с помощю буквы Гаммы

				found = false //Флаг для проверки (Индивидуальная проверка для case 0)
				for i, Letter := range inG {
					if Letter == firsChar {
						IndexChord = append(IndexChord, i)
						fmt.Print(ToRoman(i), rest, "  ")
						TypeCh = append(TypeCh, rest)
						found = true
					}
				}
				if !found {
					return fmt.Errorf("1")
				}
			}
		}
	} // Тут уже процесс сохронение
	IndxCh.Save["Save"] = IndexChord
	IndxCh.SaveType["SaveType"] = TypeCh
	IndxCh.saves(IndexChord, TypeCh)
	// Мне нужно выяснить сколько аккордов было написано и написать так при каждой итераций он их разделял и выводил их на ружу. Затем я их вычеслю в гамме и найду их индекс в гамме и выведу на ружу
	return nil
}
func BaseSteps() *SaveSteps {
	return &SaveSteps{Save: make(map[string][]int), SaveType: make(map[string][]string)}
}
func (s *SaveSteps) saves(sv []int, st []string) error {
	file, err := os.Create("data.json")
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(sv)
	//err = encoder.Encode(st)
	if err != nil {
		return err
	}
	//fmt.Println("\nМапа сохранена в файл data.json")
	return nil
}

func (s *SaveSteps) load() (error, []int, []string) {
	file, err := os.Open("data.json")
	if err != nil {
		return err, nil, nil
	}
	defer file.Close()

	var loadedData []int
	var Types []string
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&loadedData)
	err = decoder.Decode(&Types)
	if err != nil {
		return err, nil, nil
	}
	//	fmt.Printf("\nЗагруженная мапа из файла:%d", loadedData)
	return nil, loadedData, Types
}

func (k *Key) ConverKey(tune string) error {
	sa := NewKey(tune)
	_, inG := sa.Gamma()
	_, inD, inType := BaseSteps().load()
	fmt.Println("")
	for i, idx := range inD {
		if idx >= 0 && idx < len(inG) && i < len(inType) {

			fmt.Print(inG[idx], inType[i], " ")

		} else {
			fmt.Printf("Индекс %d вне диапазона\n", idx)
		}
	}
	// конвертация стирнг -> Notes
	return nil
}

// Реализовать данные гамм и тональностей. Затем при поиске Тоники сразу выдает гамму
