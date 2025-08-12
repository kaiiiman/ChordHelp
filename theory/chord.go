package theory

type steps int

const (
	I   steps = 0
	II        = 1
	III       = 2
	IV        = 3
	V         = 4
	VI        = 5
	VII       = 6
)

func ToRoman(i int) string {
	romans := []string{"I", "II", "III", "IV", "V", "VI", "VII"}
	if i >= 0 && int(i) < len(romans) {
		return romans[i]
	}
	return "?"
}

type Chord struct {
	ton string
	steps
	Type string
}

func (k *Key) ChordConv(ch ...string) {

}

// func FindIndex(ch string) (string, int) {
// 	// firstChar := string([]rune(ch)[0])
// 	runes := []rune(ch)
// 	if len(runes) == 0 {
// 		return "", -1
// 	}
// 	targetNote := string(runes[0])
// 	for chordName, notes := range KeyBD.g {
// 		for i, note := range notes {
// 			if string(note) == targetNote {
// 				return chordName, i
// 			}

// 		}
// 	}
// 	return "", -1

// }

// rest := ch[1:]
// k := KeyBD{g: make(map[string][]Notes)}
// k.g["Am"] = []Notes{A, B, C, D, E, F, G}
// for i, letter := range k.g {
// 	if letter == firstChar {
// 		fmt.Println(i, rest)
// 		return i
// 	}

// return -1

// Поис индекса
