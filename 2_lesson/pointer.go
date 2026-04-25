package main

import (
	"fmt"
)

func po() {
	a := 200
	b := &a
	c := &a
	*b += *c
	fmt.Println(a, *b, b, &a)
}
