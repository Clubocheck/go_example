package main

import (
	"fmt"
	"math"
)

func d1() {
	var n int
	fmt.Scan(&n)
	fmt.Print(n/100 + (n/10)%10 + n%10)
}

func d2() {
	var n int
	fmt.Scan(&n)
	fmt.Print(n/100 + ((n/10)%10)*10 + (n%10)*100)
}

func d3() {
	var k int
	fmt.Scan(&k)
	h := k / 3600
	m := (k - h*3600) / 60

	fmt.Printf("It is %d hours %d minutes.", h, m)
}

func d4() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)
	if a*a+b*b == c*c {
		fmt.Print("Прямоугольный")
	} else {
		fmt.Print("Непрямоугольный")
	}
}
func d5() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)
	if a+b > c && a+c > b && b+c > a {
		fmt.Print("Существует")
	} else {
		fmt.Print("Не существует")
	}
}

func d6() {
	var a, b, d uint64
	var c float32
	fmt.Scan(&a, &b)
	fmt.Println(a, b)
	d = a + b
	c = float32(d)
	c /= 2
	fmt.Print(c)
}

func d7() {
	var n, c int
	fmt.Scan(&n)

	sl := make([]int, n)

	for i := range sl {
		fmt.Scan(&sl[i])
		if sl[i] == 0 {
			c++
		}
	}
	fmt.Print(c)
}

func d8() {
	var n, c, m int
	fmt.Scan(&n)

	sl := make([]int, n)

	for i := range sl {
		fmt.Scan(&sl[i])
	}
	for i := range sl {
		//fmt.Println(sl[i])
		if i == 0 {
			m = sl[i]

		}
		if sl[i] < m {
			m = sl[i]
			c = 1
		} else if sl[i] == m {
			c++
		}
	}
	fmt.Print(c)
}

func d9() {
	var n, c int
	fmt.Scan(&n)

	for {
		switch {
		case n >= int(math.Pow(10, 7)):
			c += n / int((math.Pow(10, 7)))
			fallthrough
		case n >= int(math.Pow(10, 6)):
			c += n / int((math.Pow(10, 6))) % 10
			fallthrough
		case n >= int(math.Pow(10, 5)):
			c += n / int((math.Pow(10, 5))) % 10
			fallthrough
		case n >= int(math.Pow(10, 4)):
			c += n / int((math.Pow(10, 4))) % 10
			fallthrough
		case n >= int(math.Pow(10, 3)):
			c += n / int((math.Pow(10, 3))) % 10
			fallthrough
		case n >= int(math.Pow(10, 2)):
			c += n / int((math.Pow(10, 2))) % 10
			fallthrough
		case n >= int(math.Pow(10, 1)):
			c += n / int((math.Pow(10, 1))) % 10
			fallthrough
		case n < 10:
			c += n % 10
		}
		if c < 10 {
			fmt.Print(c)
			break
		} else {
			n = c
			c = 0
		}
	}

}

func d10() {
	var a, b int
	var f bool
	fmt.Scan(&a, &b)

	for i := b; i >= a; i-- {
		if i%7 == 0 {
			fmt.Print(i)
			f = true
			break
		}
	}
	if !f {
		fmt.Print("NO")
	}

}

func d11() {
	var n int
	fmt.Scan(&n)
	print(n, " ")
	switch {
	case n != 11 && n%10 == 1:
		print("korova") //1 21
	case n != 12 && (n%10 == 2 || n%10 == 3 || n%10 == 4):
		print("korovy") //2-4 22-24
	default:
		print("korov") //5-20
	}
}

func d12() {
	var n, p int
	var c float64
	var f bool
	fmt.Scan(&n)
	for {
		if int(math.Pow(2, c)) <= n {
			p = int(math.Pow(2, c))
			c++
			if f {
				fmt.Print(" ")
			}
			fmt.Print(p)
			f = true
		} else {
			break
		}
	}

}
func fibn(n uint64) uint64 {
	if n == 1 || n == 2 {
		return 1
	} else {
		fibN := fibn(n-1) + fibn(n-2)
		return fibN
	}
}

func d13() {
	var n, i uint64
	fmt.Scan(&n)
	for i = 1; i < n; i++ {
		if n == fibn(i) {
			fmt.Print(i)
			break
		}

		if n < fibn(i) {
			fmt.Print(-1)
			break
		}
	}
}

func d14() {
	var n int
	fmt.Scan(&n)
	d := make([]int, 1)
	for i := 0; n > 0; i++ {
		d[i] = n % 2
		n /= 2
	}
	for i := len(d) - 1; n >= 0; i-- {
		fmt.Print(d[i])
	}
	fmt.Printf("\n%b", n)
}

func d15() {
	var a, n int
	fmt.Scan(&a, &n)
	for i := 1; i < a; i *= 10 {
		if (a/i)%10 != n {
			defer fmt.Print((a / i) % 10)
		}
	}

}

func main() {
	//d1()
	//d2()
	//d3()
	//d4()
	//d5()
	//d6()
	//d7()
	//d8()
	//d9()
	//d10()
	//d11()
	//d12()
	//d13()
	//d14()
	d15()

}
