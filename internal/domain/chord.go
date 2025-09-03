package domain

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

func ToRoman(i int) string {
	romans := []string{"I", "II", "III", "IV", "V", "VI", "VII"}
	if i >= 0 && int(i) < len(romans) {
		return romans[i]
	}
	return "?"
}
