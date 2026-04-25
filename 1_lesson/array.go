package main

import "fmt"

func fnA(a [3]int) {
	//a[1] = 15
}

func fnB(a []int) {
	a[1] = 15
}

func array() {
	/*
		var workArray [10]uint8
		//fmt.Scan(&workArray)
		for idx := range workArray {
			fmt.Scan(&workArray[idx])
		}
		var swapArray [6]uint8
		//fmt.Scan(&workArray)
		for idx := range swapArray {
			fmt.Scan(&swapArray[idx])
		}

		bubble := workArray[swapArray[0]]
		workArray[swapArray[0]] = workArray[swapArray[1]]
		workArray[swapArray[1]] = bubble

		bubble = workArray[swapArray[2]]
		workArray[swapArray[2]] = workArray[swapArray[3]]
		workArray[swapArray[3]] = bubble

		bubble = workArray[swapArray[4]]
		workArray[swapArray[4]] = workArray[swapArray[5]]
		workArray[swapArray[5]] = bubble

		//fmt.Print(workArray)

		for idx := range workArray {
			fmt.Print(workArray[idx], " ")
		}
	*/
	a := [3]int{1, 2, 3}
	b := []int{1, 2, 3}

	fnA(a)
	fnB(b)

	fmt.Println(a) // [1 2 3]
	fmt.Println(b) // [1 15 3]
}
