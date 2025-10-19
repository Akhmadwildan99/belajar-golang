package main

import "fmt"

type Filter func(string) string

func sayHelloWithFilter(name string, filter Filter) {
	nameFiltered := filter(name)
	fmt.Println("Hello", nameFiltered)
}

func spamFilter(name string) string {
	if name == "anjing" {
		return "..."
	} else if name == "babi" {
		return "..."
	} else {
		return name
	}
}

func main() {
	sayHelloWithFilter("Akhmad Wildan", spamFilter)
	sayHelloWithFilter("anjing", spamFilter)
	sayHelloWithFilter("babi", spamFilter)
	sayHelloWithFilter("ucup", spamFilter)
}