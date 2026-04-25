package main

import "fmt"

func fr() {
	/*
				var n, b, sum int
				fmt.Scan(&n)
				for i := 1; i <= n; i++ {
					fmt.Scan(&b)
					if b < 100 && b >= 10 && b%8 == 0 {
						sum += b
					}

				}
				fmt.Println(sum)

			var max, sum, inp int

			for i := 1; i != 0; {
				fmt.Scan(&inp)
				i = inp
				switch {
				case i > max:
					max = i
					sum = 1
				case i == max:
					sum += 1
				}
			}
			fmt.Println(sum)


		var n, c, d int
		fmt.Scan(&n, &c, &d)
		for i := 1; i <= n; i++ {
			if i%c == 0 && i%d != 0 {
				fmt.Print(i)
				break
			}
		}
	*/
	var n int
	/*OuterLoop:

		for {
			fmt.Scan(&n)
			switch {
			case n < 10:
				continue
			case n > 100:
				break OuterLoop
			default:
				fmt.Println(n)
			}
		}
	}*/

	for {
		fmt.Scan(&n)
		if n < 10 {
			continue
		} else if n > 100 {
			break
		} else {
			fmt.Println(n)
		}
	}
}
