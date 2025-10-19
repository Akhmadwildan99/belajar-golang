package main

import "fmt"

func getGoodBy(name string) string {
	return "Good Bye " + name
}

func main() {

	goodBye := getGoodBy
	fmt.Println(goodBye("Akhmad Wildan"))

	sayGoodBye := goodBye
	fmt.Println(sayGoodBye("Akhmad Wildan 2"))
}