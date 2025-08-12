package main

import (
	"github/kaiiiman/ChordHelp/theory"
)

func main() {

	A := theory.NewKey("Am")
	A.FindindexCh("C", "E9", "Cm-5")
	A.ConverKey("Gm")
	// Мне нужен метод который предобразует аккорды в индекс гаммы и выводить их

}
