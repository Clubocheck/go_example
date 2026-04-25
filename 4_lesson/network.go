package main

import (
	"net"
	"fmt"
	"log"
	"strings"
)

func main1(){
	conn, err := net.Dial("TCP", "127.0.0.1:8081")

	if err != nil {
		log.Println(err)
	}
	defer conn.Close()

	for i:=0;i<3;i++{
		message := make([]byte, 1024) // создаём буфер
		n, err := conn.Read(message)
		if err != nil {
			log.Println(err)
		}
		fmt.Println(strings.ToUpper(string(message[:n])))
	}

}

