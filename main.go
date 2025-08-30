// cSpell:enable
// этоt комментariй должен подсвечиваться с ошибками
package main

import (
	"bytes"
	"github/kaiiiman/ChordHelp/menu"
)

var buf bytes.Buffer
var AllChords []string

func main() {
	menu.Menu()
	menu.ReadInputString(&buf) // мы пишем аккорды очень классно этто

	// A := theory.NewKey("Am")
	// A.FindindexCh("C", "E9", "Cm-5")
	// A.ConverKey("Gm")
	// Мне нужен метод который предобразует аккорды в индекс гаммы и выводить их

}
