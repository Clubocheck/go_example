package main

import "fmt"

type batteryForTest struct {
	empty   uint
	charged uint
}

func (b batteryForTest) String() string {
	var sempty, scharged string
	for i := uint(0); i < b.empty; i++ {
		sempty += " "
	}
	for i := uint(0); i < b.charged; i++ {
		scharged += "X"
	}
	return fmt.Sprintf("[%s%s]", sempty, scharged)
}

func itf2() {
	var (
		count   uint
		battery batteryForTest
		sinput  string
	)

	fmt.Scan(&sinput)

	count = uint(len(sinput))

	for i := uint(0); i < count; i++ {
		if sinput[i] == '0' {
			battery.empty++
		} else {
			battery.charged++
		}
	}
	fmt.Println(battery)
}
