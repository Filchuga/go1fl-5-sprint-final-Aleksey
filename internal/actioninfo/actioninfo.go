package actioninfo

import (
	"fmt"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(dataset string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			fmt.Println("Ошибка парсинга данных:", err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Println("Ошибка получения информации:", err)
			continue
		}
		fmt.Println(info)
	}
}
