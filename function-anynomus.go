package main

import "fmt"

type Blacklist func(string) bool

func registerBlacklist(bl Blacklist, value string) {
	if(bl(value)) {
		fmt.Println("Value", value, "is blacklisted")
	} else {
		fmt.Println("Value", value, "is allowed")
	}
}

func main() {
	blacklist := func (name string) bool {
		return name == "anjing" || name == "babi"
	}

	registerBlacklist(blacklist, "anjing")
	registerBlacklist(blacklist, "Wildan")

	
}