package main

import "fmt"

func form() {
	var num float64
	fmt.Println("input num:")
	fmt.Scan(&num)
	if num < 0.0001 {
		fmt.Printf("число %2.2f не подходит", num)
	} else if num > 10000 {
		fmt.Printf("%e", num)
	} else {
		num *= num
		fmt.Printf("%.4f", num)
	}
	var a float64 = 100.123456789
	result := fmt.Sprintf("%.2f", a)
	fmt.Printf("\n%q %T", result, result) // вывод: "100.12"
	// result будет типа string
}
