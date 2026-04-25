package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

func main6() {
	var a, b, c, d int
	fmt.Scan(&a, &b, &c, &d)

	fPay := a

	outMb := d - b

	if outMb > 0 {
		fPay += outMb * c
	}
	fmt.Println(fPay)
}

func main7() {
	var a, cut, step2 uint
	fmt.Scan(&a)

	for i := 0; ; i++ {
		if a == 1 {
			cut = 0
			break
		}
		step2 = uint(math.Pow(2, float64(i+1)))
		if a <= step2 {
			cut = uint(i + 1)
			break
		}
	}
	fmt.Println(cut)
}

func main8() {
	var sumT, timeS, floors, idxS int
	fmt.Scan(&floors, &timeS)

	flArr := make([]int, floors, floors)

	for i := 0; i < floors; i++ {
		fmt.Scan(&flArr[i])
	}

	fmt.Scan(&idxS)
	idxS--

	switch {
	case flArr[idxS]-flArr[0] <= timeS:
		for i := 1; i < floors; i++ {
			sumT += flArr[i] - flArr[i-1]
		}
	case flArr[floors-1]-flArr[idxS] <= timeS:
		for i := floors - 1; i > 0; i-- {
			sumT += flArr[i] - flArr[i-1]
		}
	case flArr[idxS]-flArr[0] >= flArr[floors-1]-flArr[idxS]:
		for i := idxS + 1; i < floors; i++ {
			sumT += flArr[i] - flArr[i-1]
		}
		sumT += flArr[floors-1] - flArr[idxS]
		for i := idxS; i > 0; i-- {
			sumT += flArr[i] - flArr[i-1]
		}
	case flArr[floors-1]-flArr[idxS] > flArr[idxS]-flArr[0]:
		for i := idxS; i > 0; i-- {
			sumT += flArr[i] - flArr[i-1]
		}
		sumT += flArr[idxS] - flArr[0]
		for i := idxS + 1; i < floors; i++ {
			sumT += flArr[i] - flArr[i-1]
		}
	}
	fmt.Println(sumT)
}

func main9() {
	var n, k, sumbef, sumaft, count int
	count = 9
	fmt.Scan(&n, &k)
	arr := make([]int, n, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	} /*
		n, k = 3, 1
		arr := []int{99, 5, 85}*/

	for _, a := range arr {
		sumbef += a
	}
	sort.Slice(arr, func(i, j int) bool {
		return arr[i] > arr[j]
	})

	for j := 0; j < k; j++ {
		var m_digit []int = []int{0, 0}
		var flag bool

		for i := count; i >= 0; i-- {
			b := int(math.Pow(10, float64(i)))
			if arr[0] >= b {
				m_digit[0] = i
				break
			}
		}

		for i := 0; i < n; i++ {
			if arr[i] >= int(math.Pow(10, float64(m_digit[0]))) {
				m_digit[1] = i
			} else {

				break
			}
		}
		for i := m_digit[1]; i > 0; i-- {
			if arr[m_digit[1]]/int(math.Pow(10, float64(m_digit[0]))) != 9 {
				arr[m_digit[1]] = (arr[m_digit[1]] % int(math.Pow(10, float64(m_digit[0])))) + 9*int(math.Pow(10, float64(m_digit[0])))
				flag = true
				break
			}
		}
		if !flag && count != 0 {
			k++
			count--
		}

		sort.Slice(arr, func(i, j int) bool {
			return arr[i] > arr[j]
		})

	}
	for _, a := range arr {
		sumaft += a
	}
	fmt.Println(sumaft - sumbef)
}

func main() {
	var l, r, sum int
	fmt.Scan(&l, &r)
	var m_digit []int = []int{0, 0}

	for i := 18; i >= 0; i-- {
		if l >= int(math.Pow(10, float64(i))) {
			m_digit[0] = i
			break
		}
	}

	for i := 18; i >= 0; i-- {
		if r >= int(math.Pow(10, float64(i))) {
			m_digit[1] = i
			break
		}
	}

	sum = m_digit[1] - m_digit[0] - 1

	lenL, _ := strconv.Atoi(strings.Repeat("1", 0))
	lenR, _ := strconv.Atoi(strings.Repeat("1", 1))

	fmt.Println(lenL, lenR, sum)

}
