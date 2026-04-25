package main

import (
	"fmt"
	"math"
	"strings"
)

func Input2Tnt() (int, int) {
	var a, b int
	fmt.Scan(&a, &b)
	return a, b
}

func InputStr() string {
	var s string
	fmt.Scan(&s)
	return s
}

func F1() {
	a, b := Input2Tnt()
	fmt.Println(math.Hypot(float64(a), float64(b)))
}

func F2() {
	var text1, text2 string
	text1 = InputStr()
	for i := 0; i < len(text1); i++ {
		text2 += string(text1[i]) + "*"
	}
	text2 = strings.Trim(text2, "*")
	fmt.Println(text2)
}

func F2dop() {
	fmt.Println(strings.Join(strings.Split(InputStr(), ""), "*"))
}

func F3() {
	m := byte(0)
	text := InputStr()
	l := len(text)
	for i := 0; i < l; i++ {
		t := text[i]
		if t > m {
			m = text[i]
		}
	}
	fmt.Print(string(m))
}

func F4() {
	text := InputStr()
	var tt int
	l := len(text)
	for i := 0; i < l; i++ {
		t := text[i] - '0'
		tt = int(t * t)
		fmt.Print(tt)
	}
}

func tasks() {
	F4()

}
