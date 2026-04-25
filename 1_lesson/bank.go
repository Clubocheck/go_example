package main

import "fmt"

func NewDeposite(deposite int, percent int) int {
	sup := deposite * percent
	sup /= 100
	sup += deposite
	return (sup)
}

func bank() {
	var x, p, y, countYear int
	//fmt.Println("Введите сумму вклада, процент и сумма для вывода")
	fmt.Scan(&x, &p, &y)

	for x <= y {
		x = NewDeposite(x, p)
		countYear++
	}
	fmt.Println(countYear)
}
