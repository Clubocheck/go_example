package main

import "fmt"

func work(x int) int {
	return x * x
}

func m() {
	var sl [10]int
	for i := 0; i < 10; i++ {
		fmt.Scan(&sl[i])
	}

	m := make(map[int]int)

	for i := range sl {
		if _, inMap := m[sl[i]]; !inMap {
			m[sl[i]] = work(sl[i])
			fmt.Print(m[sl[i]])
		} else {
			fmt.Print(m[sl[i]])
		}
		fmt.Print(" ")
	}
}

func maps() {
	groupCity := map[int][]string{
		10:   []string{"Деревня", "Село"},        // города с населением 10-99 тыс. человек
		100:  []string{"Город", "Большой город"}, // города с населением 100-999 тыс. человек
		1000: []string{"Миллионик"},              // города с населением 1000 тыс. человек и более
	}
	cityPopulation := map[string]int{
		"Село":      100,
		"Миллионик": 500,
		"Город":     150,
	}
	m := append(groupCity[10], groupCity[1000]...)

	for i := range m {
		//fmt.Println(i)
		if _, inMap := cityPopulation[m[i]]; inMap {
			delete(cityPopulation, m[i])
		}
	}
	fmt.Println(cityPopulation)
}
