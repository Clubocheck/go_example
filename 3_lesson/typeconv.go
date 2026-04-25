package main

import (
	"bufio"
	"fmt"

	//"io"
	"os"
	"strconv"
	"unicode"
	//"strings"
	//"bytes"
)

func adding(s1 string, s2 string) int64 {
	var str1, str2 string
	for i := range s1 {
		if unicode.IsDigit(rune(s1[i])) {
			str1 += string(s1[i])
		}
	}

	for i := range s2 {
		if unicode.IsDigit(rune(s2[i])) {
			str2 += string(s2[i])
		}
	}
	num1, _ := strconv.ParseInt(str1, 10, 64)
	num2, _ := strconv.ParseInt(str2, 10, 64)

	return num1 + num2
}

func add() {
	var s1, s2 string
	fmt.Scan(&s1, &s2)
	fmt.Print(adding(s1, s2))
}

func typeconvv() {
	var (
		numstr1, numstr2 string
		num1, num2       float64
		f                bool
	)

	str, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}
	for i := 0; i < len(str); i++ {
		if unicode.IsDigit(rune(str[i])) {
			if !f {
				numstr1 += string(str[i])
			} else {
				numstr2 += string(str[i])
			}
		}

		if rune(str[i]) == 44 { //44
			if !f {
				numstr1 += "."
			} else {
				numstr2 += "."
			}

		}
		if rune(str[i]) == 59 { //59
			f = true
		}
	}
	num1, _ = strconv.ParseFloat(numstr1, 64)
	num2, _ = strconv.ParseFloat(numstr2, 64)
	fmt.Printf("%.4f", num1/num2)

}

func ExampleClosure() {
	fn := func() func(int) int {
		count := 0
		return func(i int) int {
			count++
			return count * i
		}
	}()

	for i := 5; i <= 10; i++ {
		fmt.Println(fn(i))
	}

	// Output:
	// 1
	// 4
	// 9
	// 16
	// 25
}

func anon() {
	fn := func(i uint) uint {
		var (
			convI uint64
			convS string
			s     string = strconv.FormatUint(uint64(i), 10)
		)
		f := func(f string) bool {
			g, _ := strconv.ParseUint(f, 10, 64)
			if g%2 == 0 && g != 0 {
				return true
			} else {
				return false
			}
		}
		for j := range s {
			if f(string(s[j])) {
				convS += string(s[j])
			}
		}
		convI, _ = strconv.ParseUint(convS, 10, 64)

		if convI == 0 {
			return 100
		} else {
			return uint(convI)
		}

	}
	fmt.Println(fn(590059))
}
