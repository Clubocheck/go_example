package main

import (
	"errors"
	"fmt"
)

func divide(a int, b int) (int, error) {
	if b == 0 {
		return -1, errors.New("ошибка")
	}
	return a / b, nil
}

func err() {
	var a, b int
	_, err := fmt.Scan(&a, &b) // fmt.Scan возвращает два параметра, первый — это количество считанных значений, второй — ошибка
	if err != nil {
		fmt.Println("ошибка") // Выводим сообщение об ошибке, если она возникла
	} else {
		m, e := divide(a, b)
		if e != nil {
			fmt.Println("ошибка")
		} else {
			fmt.Println(m) // Выводим результат, если ошибок нет
		}
	}
}
