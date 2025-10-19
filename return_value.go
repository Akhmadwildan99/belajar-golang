package main

import "fmt"

func getFullName() (string, string) {
	return "Akhmad", "Wildan"
}

func main() {

	firstName, _ := getFullName()
	fmt.Println(firstName)

	_, lastName := getFullName()
	fmt.Println(lastName)

	first, last := getFullName()
	fmt.Println(first, last)
}