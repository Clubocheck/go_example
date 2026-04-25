package main

import (
	"fmt"
)

func sumInt(a ...int) (sum int, count int) {
	for i := range a {
		count++
		sum += a[i]
	}
	return count, sum
}

func func1() {
	a, b := sumInt(1, 0)
	fmt.Println(a, b)
}
