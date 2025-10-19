package main

import "fmt"

func main() {
	var students [3]string

	students[0] = "Wildan"
	students[1] = "Akhmad"
	students[2] = "Budi"

	fmt.Println(students[0])
	fmt.Println(students[1])
	fmt.Println(students[2])

	fmt.Println(len(students))

	var values = [3]int{
		90,
		80,
		70,
	}

	fmt.Println(values)

	var lagi [3]int = [3]int{90, 80, 70}
	fmt.Println(lagi)

	var lagiLagi = [...]string{
		"Wildan",
		"Akhmad",
		"Budi",
	}
	fmt.Println(lagiLagi)

	fmt.Println(len(lagiLagi))

	var twoDimensional [2][3]int = [2][3]int{
		[3]int{90, 80, 70},
		[3]int{80, 70, 60},
	}

	fmt.Println(twoDimensional)
	fmt.Println(twoDimensional[0][0])
	fmt.Println(twoDimensional[0][1])
	fmt.Println(twoDimensional[0][2])
	fmt.Println(twoDimensional[1][0])
	fmt.Println(twoDimensional[1][1])
	fmt.Println(twoDimensional[1][2])
}