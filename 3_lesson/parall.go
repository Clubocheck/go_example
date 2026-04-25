package main

import (
	"container/list"
	"fmt"
)

func Task(ch chan int, n int) {
	ch <- n
}

func task2(ch chan string, s string) {
	for i := 0; i < 5; i++ {
		ch <- s + " "

	}
}

func removeDuplicates(inputStream chan string, outputStream chan string) {
	/*var (
		s []string
		j int = 0

	)*/

	s := make([]string, 10)
	j := 0

	for i := range inputStream {
		f := true
		if len(s) == 0 {
			s[j] = i
			outputStream <- s[j]
			j++
			continue
		}
		for c := range s {
			if s[c] == s[j] {
				f = false
			}
		}

		if f {
			s[j] = i
			outputStream <- s[j]
			j++
		}

	}

	close(outputStream)

}

func calculator(firstChan <-chan int, secondChan <-chan int, stopChan <-chan struct{}) <-chan int {
	c := make(chan int)
	defer close(c)
	select {
	case a := <-firstChan:
		c <- a * a
	case b := <-secondChan:
		c <- b * 3
	case <-stopChan:
		return nil
	}
	return c
}

func calculator1(arguments <-chan int, done <-chan struct{}) <-chan int {
	c := make(chan int)
	sum := 0
	defer close(c)
	go func() {
		for {
			select {
			case a := <-arguments:
				sum += a * a
			case <-done:
				c <- sum
				break
			}
		}
	}()
	return c
}

func merge2Channels(fn func(int) int, in1 <-chan int, in2 <-chan int, out chan<- int, n int) {
	go func() {
		for i := 0; i < n; i++ {

			a, b := <-in1, <-in2
			go func() {
				a = fn(a)
			}()
			go func() {
				b = fn(b)
			}()

			out <- a + b

		}
	}()

}

func ReverseList(l *list.List) *list.List {
	reversedList := list.New()
	for temp := l.Front(); temp != nil; temp = temp.Next() {
		reversedList.PushFront(temp.Value)
	}
	return reversedList
}

func printList(queue *list.List) {
	for temp := queue.Front(); temp != nil; temp = temp.Next() {
		fmt.Print(temp.Value)
	}
	fmt.Println()
}

func main() {

	task := list.New()

	for i := 0; i < 10; i++ {
		task.PushBack(i)
	}
	printList(task)
	// 0123456789

	printList(ReverseList(task))
	// 9876543210

}
