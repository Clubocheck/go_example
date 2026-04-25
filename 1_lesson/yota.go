package main

import "fmt"

/*const (
	a = iota + 1
	_
	b
	c
	d = c + 2
	t
	i
	i2 = iota + 2
)*/

func yo() {
	//fmt.Println(i2)

	var num int
	fmt.Scan(&num)
	//num = 22
	/*
				switch {
				case num < 0:
					fmt.Print("Число отрицательное")
				case num > 0:
					fmt.Print("Число положительное")
				default:
					fmt.Print("Ноль")
				}

			firstnum := num / 100
			secondnum := (num - 100*firstnum) / 10
			thirdtnum := num % 10

			if firstnum != secondnum && firstnum != thirdtnum && secondnum != thirdtnum {
				fmt.Print("YES")
			} else {
				fmt.Print("NO")
			}

			switch {
			case num == 10000:
				fmt.Println(1)
			case num > 1000:
				fmt.Println(num / 1000)
			case num > 100:
				fmt.Println(num / 100)
			case num > 10:
				fmt.Println(num / 10)
			default:
				fmt.Println(num % 10)
			}


		n1 := num / 100000
		n2 := (num / 10000) % 10
		n3 := (num / 1000) % 10
		n4 := (num / 100) % 10
		n5 := (num / 10) % 10
		n6 := num % 10

		HappyChecker := n1 + n2 + n3 - (n4 + n5 + n6)

		if HappyChecker == 0 {
			fmt.Print("YES")
		} else {
			fmt.Print("NO")
		}
	*/

	if (num%4 == 0 && num%100 != 0) || num%400 == 0 {
		fmt.Print("YES")
	} else {
		fmt.Print("NO")
	}
}
