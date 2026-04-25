package main

import (
	"fmt"
	"math"
)

func helloGo() {
	fmt.Println("I like Go!")
	fmt.Println("I like Go!")
	fmt.Println("I like Go!")
	fmt.Println(math.MaxUint8)
	var a float32
	var b float32
	a = 1.01
	b = 0.99
	c := a - b
	var aa float64
	var bb float64
	aa = 1.01
	bb = 0.99
	cc := aa - bb
	d := 1.01 - 0.99
	fmt.Print(c, " ", cc, " ", 1.01-0.99, " ", d)
	fmt.Println("ferfrfrf")
	fmt.Println("ferfrfrrf")
	fmt.Println("ferfrrrf")
	fmt.Printf("")
	count := len("abcd")
	for i := 0; i < count; i++ {
		fmt.Print("abcd"[i])
		fmt.Println(string("abcd"[i]))
	}
	//fmt.Println(","[0])
	//for i := 0; i < 96; i++ {
	//fmt.Println(string(i))
	//}
	//var symbol int32 = '\u7777'
	//var symbol1 uint64 = '\u5555' // так тоже прокатит, памяти только больше сожрет
	// Будет какая нибудь ерунда типа иероглифа, можно проверить)
	//fmt.Println(string(symbol) + " " + string(symbol1))

}
