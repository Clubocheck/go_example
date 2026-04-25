package main

import "fmt"

func LetterInText(letter int, text int) bool {
	switch {
	case text == 10000:
		if letter == 1 || letter == 0 {
			return true
		}
	case text > 1000:
		if letter == ((text / 1000) % 10) {
			return true
		}
		fallthrough
	case text > 100:
		if letter == ((text / 100) % 10) {
			return true
		}
		fallthrough
	case text > 10:
		if letter == ((text / 10) % 10) {
			return true
		}
		fallthrough
	default:
		if letter == (text % 10) {
			return true
		}
	}
	return false
}

func counts() {
	var a, b int
	var printstart bool = false
	fmt.Scan(&a, &b)
	switch {
	case a == 10000:
		if LetterInText(1, b) {
			fmt.Print(1)
			printstart = true
		}
		if LetterInText(0, b) {
			if printstart {
				fmt.Print(" ")
			}
			fmt.Print(0)
			printstart = true
		}
	case a > 1000:
		if LetterInText((a/1000)%10, b) {
			if printstart {
				fmt.Print(" ")
			}
			fmt.Print((a / 1000) % 10)
			printstart = true
		}
		fallthrough
	case a > 100:
		if LetterInText((a/100)%10, b) {
			if printstart {
				fmt.Print(" ")
			}
			fmt.Print((a / 100) % 10)
			printstart = true
		}
		fallthrough
	case a > 10:
		if LetterInText((a/10)%10, b) {
			if printstart {
				fmt.Print(" ")
			}
			fmt.Print((a / 10) % 10)
			printstart = true
		}
		fallthrough
	default:
		if LetterInText(a%10, b) {
			if printstart {
				fmt.Print(" ")
			}
			fmt.Print(a % 10)
			printstart = true
		}
	}

}
