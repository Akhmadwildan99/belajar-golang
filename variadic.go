package main

import "fmt"

func sumAll(numbers ...int) int {
	fmt.Println(numbers)
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

func main() {
	total := sumAll(10, 20, 30, 40, 50)
	fmt.Println("Total:", total)

	slice := []int{10, 20, 30, 40, 50, 60}
	total = sumAll(slice...)
	fmt.Println("Total:", total)
}