package main

import "fmt"

func inout() {
	/*
			var a int
			fmt.Print("Введите а ")
			fmt.Scan(&a)
			a *= 2
			a += 100
			fmt.Print(a)


		var a int
		var b int
		fmt.Scan(&a) // считаем переменную 'a' с консоли
		fmt.Scan(&b) // считаем переменную 'b' с консоли

		a = a * a
		b = b * b
		c := a + b
		fmt.Println(c)
	*/
	var a int
	fmt.Scan(&a) // считаем переменную 'a' с консоли
	h := a / 30
	m := (a % 30) * 2

	fmt.Println("It is", h, "hours", m, "minutes.")

}
