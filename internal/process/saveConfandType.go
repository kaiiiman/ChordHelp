package process

var TypeChAll []string
var ConfigAll []int // cofig сосуд для индексов
func saveConf(conf []int) {
	for i := range conf {
		ConfigAll = append(ConfigAll, i)

	}
}
func SaveTypeCh(t []string) {
	for _, i := range t {
		TypeChAll = append(TypeChAll, i)
	}
}
