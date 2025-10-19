package main

import "fmt"

func main() {
	for i := 0; i < 20; i++ {
		fmt.Println("Perulangan ke", i)
	}

	names := []string{"Akhmad", "Wildan", "Pratama"}
	for i := 0; i < len(names); i++ {
		fmt.Println("Index", i, "=", names[i])
	}

	for i, name := range names {
		fmt.Println("Index", i, "=", name)
	}

	for _, name := range names {
		fmt.Println("Name", name)
	}

	for i := range names {
		fmt.Println("Index", i)
	}
}