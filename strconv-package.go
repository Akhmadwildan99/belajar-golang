package main

import (
	"strconv"
	"fmt"
)

func main() {
	// Convert string to integer
	intValue, err := strconv.Atoi("12345")
	if err != nil {
		fmt.Println("Error converting string to integer:", err)
	} else {
		fmt.Println("String to Integer:", intValue)
	}

	// Convert integer to string
	strValue := strconv.Itoa(67890)
	fmt.Println("Integer to String:", strValue)

	// Convert string to float
	floatValue, err := strconv.ParseFloat("3.14159", 64)
	if err != nil {
		fmt.Println("Error converting string to float:", err)
	} else {
		fmt.Println("String to Float:", floatValue)
	}

	// Convert float to string
	floatStrValue := strconv.FormatFloat(2.71828, 'f', 6, 64)
	fmt.Println("Float to String:", floatStrValue)
}