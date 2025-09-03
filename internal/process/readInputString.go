package process

import (
	"bufio"
	"bytes"
	"log"
	"os"
	"strings"
)

var (
	buf       bytes.Buffer    // Основной буфер для хранание
	outputBuf strings.Builder // Буфер для форматирование вывода
)

func ReadInputString(buf *bytes.Buffer) []string {

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	} else {
		buf.WriteString(input)
	}
	input = strings.TrimSpace(input)
	chords := strings.Split(input, " ") // Пробел между вводами/
	allChords = append(allChords, chords...)
	return chords

}
