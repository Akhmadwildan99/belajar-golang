package main

import "fmt"

func main() {
	conunter := 0

	increment := func() {
		conunter++
	}

	increment()
	increment()
	increment()

	fmt.Println(conunter)
}