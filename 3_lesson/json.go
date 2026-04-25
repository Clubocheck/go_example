package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Group struct {
	ID       int
	Number   string
	Year     int
	Students []Student
}

type Student struct {
	LastName   string
	FirstName  string
	MiddleName string
	Birthday   string
	Address    string
	Phone      string
	Rating     []int
}

type Av struct {
	Average float64
}

func json1() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil && err != io.EOF {
		panic(err)
	}
	//fmt.Println(string(data))
	var gr Group
	err = json.Unmarshal(data, &gr)
	if err != nil {
		panic(err)
	}
	//fmt.Println(gr)
	var sum, count int
	for _, st := range gr.Students {
		sum += len(st.Rating)
		count++
	}
	var avg Av
	avg.Average = float64(sum) / float64(count)
	AV, ERRR := json.MarshalIndent(avg, "", "    ")
	if ERRR != nil {
		panic(ERRR)
	}
	//fmt.Printf("Average: %.1f\n", average)
	fmt.Println(string(AV))
}
