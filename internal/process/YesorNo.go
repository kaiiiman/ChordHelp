package process

import (
	"fmt"
	"strings"
)

func YesorNo() bool {
	fmt.Println("Вы хотите добавить еще аккорд ? (y/n): ")
	var confirm string
	fmt.Scan(&confirm)
	if strings.ToLower(confirm) == "y" {
		fmt.Println("Добовление аккорда продолжается...")

		return true
	} else {
		fmt.Printf("Итоговый список аккордов:%s\n", editingChords())
		RumResult()

	}
	return false
}
