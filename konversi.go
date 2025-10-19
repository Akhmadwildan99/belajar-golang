package main

import "fmt"

func main() {
	var nilai32 int32 = 32768
	var nilai64 int64 = int64(nilai32)

	var nilai8 int16 = int16(nilai64)

	fmt.Println(nilai32)
	fmt.Println(nilai64)
	fmt.Println(nilai8)


	var name = "Akhmad Wildan"
	var e byte = name[0]
	var eString string = string(e)
	fmt.Println(e)
	fmt.Println(eString)
}