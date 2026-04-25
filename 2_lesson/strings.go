package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func texttt() string {
	textt, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	textt = strings.TrimRight(textt, "\r\n")
	return textt
}

func strr() {
	textt, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	textt = strings.TrimRight(textt, "\r\n")
	text := []rune(textt)
	//text := []rune("hыть или не быть.")
	if unicode.IsUpper(text[0]) && text[len(text)-1] == '.' {
		fmt.Println("Right")
	} else {
		fmt.Println("Wrong")
	}
	//fmt.Println(text[len(text)-1])
	//fmt.Printf("%s%d %T %d\n", string(text), text, text, len(text))
	//fmt.Printf("Первый: %s ;\nВторой: %s.", string(13), string(10))
}

func pall() {
	var b string
	var f bool = true
	fmt.Scan(&b)
	n := []rune(b)
	//fmt.Print(n)
	for i := 0; i <= len(n)/2; i++ {
		if n[i] != n[len(n)-1-i] {
			f = false
			break
		}
	}
	if f {
		fmt.Println("Палиндром")
	} else {
		fmt.Println("Нет")
	}
}

func awesome() {
	var x, s string
	fmt.Scan(&x, &s)
	fmt.Print(strings.Index(x, s))

}

func half() {
	textt, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	textt = strings.TrimRight(textt, "\r\n")
	text := []rune(textt)
	tt := []rune{}
	for i := 0; i < len(text); i++ {
		//tt = append(tt, text[i])
		if i%2 != 0 {
			tt = append(tt, text[i])
		}
	}
	fmt.Print(string(tt))
}

func noRepeat() {
	text := texttt()

	for i := 0; i < len(text); i++ {
		if strings.Count(text, string(text[i])) > 1 {
			text = strings.ReplaceAll(text, string(text[i]), "")
		}
	}
	fmt.Print(text)
}

func Pass() {
	text := []rune(texttt())
	var f1, f2, f3 bool
	f2 = true
	if len(text) >= 5 {
		f1 = true
	}
	for i := 0; i < len(text); i++ {
		if !unicode.Is(unicode.Latin, text[i]) && !unicode.IsDigit(text[i]) && f2 {
			f2 = false
			break
		}
		if unicode.IsDigit(text[i]) && !f3 {
			f3 = true
		}
	}
	if f1 && f2 && f3 {
		fmt.Println("Ok")
	} else {
		fmt.Println("Wrong password")
	}

}

/*
for от 0 до лен/2			//лен = 15, лен/2 = 7, слово = параллелепипеды
0: 0 == 14	п=ы   // х = лен - 1 - х
1: 1 == 13	а=д
2=12		р=е
3=11		а=п
4=10		л=и
5=9			л=п
6=8			е=е
7: 7 == 7	л=л

//слово кеды
фор от 0 до 2
0=4-1-0=3		к=ы
1=4-1-1=2		е=д
*/
