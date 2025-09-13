package domain

import "sync"

type Steps int

const (
	I   Steps = 0
	II  Steps = 1
	III Steps = 2
	IV  Steps = 3
	V   Steps = 4
	VI  Steps = 5
	VII Steps = 6
)

var (
	chordIndex int
	indexMutex sync.Mutex
)

func ToRoman(i int) string {
	indexMutex.Lock()
	defer indexMutex.Unlock()
	romans := []string{"I", "II", "III", "IV", "V", "VI", "VII"}
	if i >= 0 && int(i) < len(romans) {
		return romans[i]
	}
	return "?"
}
func ResetChordIndex() {
	indexMutex.Lock()
	defer indexMutex.Unlock()
	chordIndex = 0
}
