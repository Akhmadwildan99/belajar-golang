package main

import (
	"fmt"
	"os"
)
func main() {

	args := os.Args	
	fmt.Println(args)

	hostname, err := os.Hostname()
	if err != nil {
		fmt.Println("Error:", err.Error())
	} else {
		fmt.Println("Hostname:", hostname)
	}
}