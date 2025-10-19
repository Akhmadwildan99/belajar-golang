package main

import "fmt"

func main(){

	name := "Wildan"
	if name == "Wildan" {
		fmt.Println(name)
	}

	if length := len(name); length > 5 {
		fmt.Println("terlalu panjang")
	} else {
		fmt.Println("nama sudah benar")
	}

	switch name {
	case "Wildan":
		fmt.Println("Hello Wildan")
	case "Budi":
		fmt.Println("Hello Budi")
	default:
		fmt.Println("Kenalan dulu ya")
	}

	switch length := len(name); {
	case length > 10:
		fmt.Println("terlalu panjang")
	case length > 5:
		fmt.Println("nama sudah benar")
	default:
		fmt.Println("nama terlalu pendek")
	}

	switch {
	case name == "Wildan":
		fmt.Println("Hello Wildan")
	case name == "Budi":
		fmt.Println("Hello Budi")
	default:
		fmt.Println("Kenalan dulu ya")
	}
}