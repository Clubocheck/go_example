package main

import "fmt"

func f1() {
	var n int
	fmt.Scan(&n)

	Slice := make([]int, n)

	for i := 0; i < len(Slice); i++ {
		fmt.Scan(&Slice[i])
	}

	fmt.Print(Slice[3])

}

func f2() {
	array := [5]int{}
	var a int
	for i := 0; i < 5; i++ {
		fmt.Scan(&a)
		array[i] = a
	}
	m := array[0]
	for _, a := range array {
		if a > m {
			m = a
		}
	}
	fmt.Print(m)
}

func f3() {
	var n int
	var ps bool = false
	fmt.Scan(&n)

	Slice := make([]int, n)

	for i := 0; i < len(Slice); i++ {
		fmt.Scan(&Slice[i])
	}

	for i, a := range Slice {
		if i%2 == 0 {
			if ps {
				fmt.Print(" ")
			}
			fmt.Print(a)
			ps = true
		}
	}
}

func f4() {
	var n, c int
	fmt.Scan(&n)

	Slice := make([]int, n)

	for i := 0; i < len(Slice); i++ {
		fmt.Scan(&Slice[i])
	}

	for _, a := range Slice {
		if a > 0 {
			c++
		}
	}
	fmt.Print(c)
}

func arrrr() {
	//f1()
	//f2()
	//f3()
	f4()

}
