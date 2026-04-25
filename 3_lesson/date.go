package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func first() {

	var (
		date   time.Time
		err    error
		inTime string
	)

	//inTime, err = io.ReadAll(os.Stdin)

	inTime, err = bufio.NewReader(os.Stdin).ReadString('\n')
	inTime = strings.TrimSpace(inTime)

	date, err = time.Parse(time.RFC3339, inTime)
	if err != nil {
		panic(err)
	}

	fmt.Println(date.Format(time.UnixDate))

}

func second() {
	//2020-05-15 08:00:00

	var (
		date   time.Time
		err    error
		inTime string
	)

	//inTime, err = io.ReadAll(os.Stdin)

	inTime, err = bufio.NewReader(os.Stdin).ReadString('\n')
	inTime = strings.TrimSpace(inTime)
	if err != nil {
		panic(err)
	}

	date, err = time.Parse("2006-01-02 15:04:05", inTime)
	if err != nil {
		panic(err)
	}

	if date.Hour() >= 13 {
		date = date.AddDate(0, 0, 1)

	}

	fmt.Println(date.Format("2006-01-02 15:04:05"))

}

func third() {
	/*Sample Input:

	13.03.2018 14:00:15,12.03.2018 14:00:15
	Sample Output:

	24h0m0s*/

	var (
		date1, date2 time.Time
		err          error
		dates        string
	)
	dates, err = bufio.NewReader(os.Stdin).ReadString('\n')
	dates = strings.TrimSpace(dates)
	if err != nil && err != io.EOF {
		panic(err)
	}

	split := strings.Split(dates, ",")

	date1, err = time.Parse("02.01.2006 15:04:05", split[0])
	if err != nil {
		panic(err)
	}
	date2, err = time.Parse("02.01.2006 15:04:05", split[1])
	if err != nil {
		panic(err)
	}

	diff := date1.Sub(date2)
	if diff < 0 {
		diff = -diff
	}

	fmt.Println(diff)
}

func date1() {
	const now = 1589570165
	var (
		aTime time.Duration
		m, s  int
	)
	fmt.Scanf("%d мин. %d сек.", &m, &s)

	aTime = time.Minute*time.Duration(m) + time.Second*time.Duration(s)

	unixTime := time.Unix(
		now, // секунды
		0,   // наносекунды
	)
	unixTime = unixTime.UTC()

	unixTime = unixTime.Add(aTime)

	// Форматируем и выводим время в строковом виде

	fmt.Println(unixTime.Format("Mon Jan 2 15:04:05 MST 2006")) // 02-01-1970 22:40:00
}
