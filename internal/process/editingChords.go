package process

import "strings"

// При удаление не будет неровностей. Сделали шаблонно
func editingChords() []string {
	// Создаем новый слайс без пустых и пробельных элементов
	result := make([]string, 0)
	for _, item := range allChords {

		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result

}
