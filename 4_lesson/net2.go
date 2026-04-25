package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

func main2() {
	var name, age string
	fmt.Scan(&name, &age)
	baseURL := "http://127.0.0.1:8080/hello"
	param := url.Values{}
	param.Add("name", name)
	param.Add("age", age)

	fullURL := baseURL + "?" + param.Encode()

	// http запрос с методом GET
	resp, err := http.Get(fullURL)
	if err != nil {
		log.Println(err)
		return
	}
	defer resp.Body.Close() // закрываем тело ответа после работы с ним

	data, err := io.ReadAll(resp.Body) // читаем ответ
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Printf("%s", data) // печатаем ответ как строку
}
