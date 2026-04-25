package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type YouStruct []struct {
	Id int `json:"global_id"`
}

func json2() {
	path := "C:\\Users\\Dina\\Downloads\\data-20190514T0100.json"

	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	enc := json.NewDecoder(file)
	var data YouStruct
	err = enc.Decode(&data)
	if err != nil {
		panic(err)
	}
	var sum int
	for _, item := range data {
		sum += item.Id
	}
	fmt.Printf("Sum: %d\n", sum)

}
