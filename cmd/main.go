package main

import (
	"bytes"
	"github/kaiiiman/ChordHelp/internal/process"
)

var buf bytes.Buffer

func main() {
	process.Menu()
	process.ReadInputString(&buf) // мы пишем аккорды
}
