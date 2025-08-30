package theory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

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
	Gs       = "Gs"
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
	save     map[string][]int
	saveType map[string][]string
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
	var TypeCh []string
	IndxCh := BaseSteps()
	// конвертация стирнг -> Notes
	var slNote []Notes
	for _, s := range ch {
		slNote = append(slNote, Notes(s))

	}
	for i, _ := range slNote {
		switch i { // Если тут индексы по порядку то он будет всех проверять
		case 0:
			firsChar := Notes([]rune(slNote[0])[0]) // Разделение первой буквы
			rest := string([]rune(slNote[0])[1:])
			// Тут уже поиск с помощю буквы Гаммы

			found := false //Флаг для проверки (Индивидуальная проверка для case 0)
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

		case 1:
			firsChar := Notes([]rune(slNote[1])[0])
			rest := string([]rune(slNote[1])[1:])
			found := false
			for i, Letter := range inG {
				if Letter == firsChar {
					IndexChord = append(IndexChord, i)
					fmt.Print(ToRoman(i), rest, "  ")
					TypeCh = append(TypeCh, rest)
					found = true

				}
			}
			if !found {
				return fmt.Errorf("первая нота '%s' не найдена в гамме", firsChar)
			}
		case 2:
			firsChar := Notes([]rune(slNote[2])[0])
			rest := string([]rune(slNote[2])[1:])
			for i, Letter := range inG {
				if Letter == firsChar {
					IndexChord = append(IndexChord, i)
					fmt.Print(ToRoman(i), rest, "  ")
					TypeCh = append(TypeCh, rest)

				}
			}
		case 3:
			firsChar := Notes([]rune(slNote[3])[0])
			rest := string([]rune(slNote[3])[1:])
			for i, Letter := range inG {
				if Letter == firsChar {
					IndexChord = append(IndexChord, i)
					fmt.Print(ToRoman(i), rest, "  ")
					TypeCh = append(TypeCh, rest)
				}
			}
		case 4:
			firsChar := Notes([]rune(slNote[4])[0])
			rest := string([]rune(slNote[4])[1:])

			for i, Letter := range inG {

				if Letter == firsChar {
					fmt.Print(ToRoman(i), rest, "  ")
					IndexChord = append(IndexChord, i)
					TypeCh = append(TypeCh, rest)
				}
			}
		case 5:
			firsChar := Notes([]rune(slNote[5])[0])
			rest := string([]rune(slNote[5])[1:])

			for i, Letter := range inG {
				if Letter == firsChar {
					fmt.Print(ToRoman(i), rest, "  ")
					IndexChord = append(IndexChord, i)
					TypeCh = append(TypeCh, rest)
				}
			}
		case 6:
			firsChar := Notes([]rune(slNote[6])[0])
			rest := string([]rune(slNote[6])[1:])

			for i, Letter := range inG {
				if Letter == firsChar {
					fmt.Print(ToRoman(i), rest, "  ")
					IndexChord = append(IndexChord, i)
					TypeCh = append(TypeCh, rest)

				}
			}
		case 7:
			firsChar := Notes([]rune(slNote[7])[0])
			rest := string([]rune(slNote[7])[1:])

			for i, Letter := range inG {
				if Letter == firsChar {
					fmt.Print(ToRoman(i), rest, "  ")
					IndexChord = append(IndexChord, i)
					TypeCh = append(TypeCh, rest)

				}
			}
		case 8:
			firsChar := Notes([]rune(slNote[8])[0])
			rest := string([]rune(slNote[8])[1:])

			for i, Letter := range inG {
				if Letter == firsChar {
					fmt.Print(ToRoman(i), rest, "  ")
					IndexChord = append(IndexChord, i)
					TypeCh = append(TypeCh, rest)

				}
			}
		case 9:
			firsChar := Notes([]rune(slNote[9])[0])
			rest := string([]rune(slNote[9])[1:])

			for i, Letter := range inG {
				if Letter == firsChar {
					fmt.Print(ToRoman(i), rest, "  ")
					IndexChord = append(IndexChord, i)
					TypeCh = append(TypeCh, rest)

				}
			}
		case 10:
			firsChar := Notes([]rune(slNote[10])[0])
			rest := string([]rune(slNote[10])[1:])

			for i, Letter := range inG {
				if Letter == firsChar {
					fmt.Print(ToRoman(i), rest, "  ")
				}
			}
			TypeCh = append(TypeCh, rest)

		}

	}
	IndxCh.save["Save"] = IndexChord
	IndxCh.saveType["SaveType"] = TypeCh
	IndxCh.saves(IndexChord, TypeCh)

	//fmt.Println(IndxCh.save)

	// Мне нужно выяснить сколько аккордов было написано и написать так при каждой итераций он их разделял и выводил их на ружу. Затем я их вычеслю в гамме и найду их индекс в гамме и выведу на ружу
	return nil
}
func BaseSteps() *SaveSteps {
	return &SaveSteps{save: make(map[string][]int), saveType: make(map[string][]string)}
}
func (s *SaveSteps) saves(sv []int, st []string) error {
	file, err := os.Create("data.json")
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(sv)
	err = encoder.Encode(st)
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
