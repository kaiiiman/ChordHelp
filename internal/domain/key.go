package domain

import (
	"errors"
	"fmt"
	"strings"
)

type Key struct {
	Tonica string
	Note   []Notes
}

type KeyBD struct {
	G map[string][]Notes
}

func (k *Key) Gamma() (error, []Notes) {
	T := k.Tonica

	ks := KeyBD{
		G: make(map[string][]Notes),
	}
	ks.G["A"] = []Notes{A, B, Cs, D, E, Fs, Gs}
	ks.G["A#m"] = []Notes{As, Bs, Cs, Ds, Es, Fs, Gs}
	ks.G["Ab"] = []Notes{Ab, Bb, C, Db, Eb, F, G}
	ks.G["Abm"] = []Notes{Ab, Bb, Cb, Db, Eb, Fb, Gb}
	ks.G["Am"] = []Notes{A, B, C, D, E, F, G}
	ks.G["Bb"] = []Notes{Bb, C, D, Eb, F, G, A}
	ks.G["B"] = []Notes{B, Cs, Ds, E, Fs, Gs, As}
	ks.G["Bm"] = []Notes{B, Cs, D, E, Fs, G, A}
	ks.G["C"] = []Notes{C, D, E, F, G, A, B}
	ks.G["C#"] = []Notes{Cs, Ds, Es, Fs, Gs, As, Bs}
	ks.G["Cb"] = []Notes{Cb, Db, Eb, Fb, Gb, Ab, Bb}
	ks.G["C#m"] = []Notes{Cs, Ds, E, Fs, Gs, A, B}
	ks.G["Cm"] = []Notes{C, D, Eb, F, G, Ab, Bb}
	ks.G["D"] = []Notes{D, E, Fs, G, A, B, Cs}
	ks.G["Dm"] = []Notes{D, E, F, G, A, Bb, C}
	ks.G["D#m"] = []Notes{Ds, Es, Fs, Gs, As, B, Cs}
	ks.G["Eb"] = []Notes{Eb, F, G, Ab, Bb, C, D}
	ks.G["Ebm"] = []Notes{Eb, F, Gb, Ab, Bb, Cb, Db}
	ks.G["E"] = []Notes{E, Fs, Gs, A, B, Cs, Ds}
	ks.G["Em"] = []Notes{E, Fs, G, A, B, C, D}
	ks.G["F"] = []Notes{F, G, A, Bb, C, D, E}
	ks.G["Fm"] = []Notes{F, G, Ab, Bb, C, Db, Eb}
	ks.G["F#m"] = []Notes{Fs, Gs, A, B, Cs, D, E}
	ks.G["Gb"] = []Notes{Gb, Ab, Bb, Cb, Db, Eb}
	ks.G["G"] = []Notes{G, A, B, Cs, D, E, Fs}
	ks.G["G#m"] = []Notes{Fs, Gs, As, B, Cs, Ds, Es}
	ks.G["Gm"] = []Notes{G, A, Bb, C, D, Eb, F}
	_, exist := ks.G[T]
	if !exist {
		return errors.New("Ошибка"), nil
	}
	return nil, ks.G[T]
}

func NewKey(ton string) *Key {
	return &Key{
		Tonica: ton,
	}
}

// Dependency Injection
func (k *Key) ConverKey(tune string) error {
	sa := NewKey(tune)
	_, inG := sa.Gamma()
	_, inD, inType := BaseSteps().Load()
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

// Ищем индекс
var TypeCh []string
var IndexChord []int

func (k *Key) FindindexCh(ch ...string) error {
	TypeCh = []string{}
	IndexChord = []int{}
	_, inG := k.Gamma()
	IndexChord = []int{} // для сохронений индексов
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
	}
	// Тут уже процесс сохронение
	IndxCh.Save["Save"] = IndexChord
	IndxCh.SaveType["SaveType"] = TypeCh
	IndxCh.Saves(IndexChord, TypeCh)
	// Мне нужно выяснить сколько аккордов было написано и написать так при каждой итераций он их разделял и выводил их на ружу. Затем я их вычеслю в гамме и найду их индекс в гамме и выведу на ружу
	return nil
}
