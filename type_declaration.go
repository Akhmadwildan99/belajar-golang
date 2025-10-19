package main

import "fmt"

func main() {

	type NoKTP string

	var ex NoKTP = "317xxxxxxxxxxx"
	fmt.Println(NoKTP(ex))
}