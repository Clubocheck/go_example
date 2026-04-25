package main

import "fmt"

func readTask() (value1 interface{}, value2 interface{}, operation interface{}) {
	value1 = "tg"
	value2 = 20
	operation = "/"
	return value1, value2, operation
}

func interf() {
	value1, value2, operation := readTask()
	var v1, v2 float64
	var s string

	fmt.Println(value1, value2, operation)

	if v, err := value1.(float64); !err {
		fmt.Printf("value=%v: %T", value1, value1)
		return
		//panic(fmt.Errorf("2кк value=%v: %T", v, v))
	} else {
		v1 = v
	}

	if v, err := value2.(float64); !err {
		fmt.Printf("value=%v: %T", value2, value2)
		return
		//panic(fmt.Errorf("1кк value=%v: %T", v, v))
	} else {
		v2 = v
	}

	if v, err := operation.(string); !err {
		fmt.Printf("value=%v: %T", operation, operation)
		return
		//panic(fmt.Errorf("1кк value=%v: %T", v, v))
	} else {
		s = v
	}

	switch s {
	case "+":
		fmt.Printf("%.4f", v1+v2)
	case "-":
		fmt.Printf("%.4f", v1-v2)
	case "*":
		fmt.Printf("%.4f", v1*v2)
	case "/":
		fmt.Printf("%.4f", v1/v2)
	default:
		fmt.Printf("неизвестная операция")
		return
		//panic(fmt.Errorf("неизвестная операция"))
	}

}
