package actioninfo

import (
	"fmt"
	"log" // <--- добавь вот эту строчку
)

// DataParser описывает поведение парсера данных об активности.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info парсит каждую строку из dataset и выводит информацию об активности.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("ошибка парсинга данных %q: %v", data, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования информации: %v", err)
			continue
		}

		fmt.Println(info)
	}
}