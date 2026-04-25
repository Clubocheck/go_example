package main

import (
	"bufio"
	"os"
	"strconv"
)

func buf() {
	var sum int
	buf := bufio.NewScanner(os.Stdin)
	for buf.Scan() {
		c, _ := strconv.Atoi(buf.Text())
		sum += c
	}
	/*
		wbuf := bufio.NewWriter(os.Stdin)
		_, _ = wbuf.WriteString(strconv.Itoa(sum))
		wbuf.Flush()*/
	os.Stdout.WriteString(strconv.Itoa(sum))
}
