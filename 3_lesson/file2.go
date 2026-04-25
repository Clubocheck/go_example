package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func StringChecker(s string) bool {
	s = strings.Trim(s, ";")
	num, err := strconv.Atoi(s)
	if err != nil {
		return false
	}
	if num == 0 {
		return true
	}
	return false
}

func file2() {
	path := "C:\\Users\\Dina\\Downloads\\task.data"
	file, errr := os.Open(path)
	if errr != nil {
		panic(errr)
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	var (
		s   string
		err error
	)

	for i := 1; err == nil; i++ {
		s, err = reader.ReadString(';')
		if err == nil {
			if StringChecker(s) {
				fmt.Printf("Строка %d: %s\n", i, s)
			}
		}

	}

	if err.Error() == "EOF" {
		fmt.Println("Файл прочитан полностью")
	} else if err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
	} else {
		fmt.Println("Я хз что произошло")
	}

}
