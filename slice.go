package main

import "fmt"

func main() {
	names := [...]string{"Wildan", "Akhmad", "Budi", "Santoso"}
	slice := names[0:3]
	fmt.Println(slice)
	fmt.Println(len(slice))
	fmt.Println(cap(slice))

	slice[0] = "Changed"
	fmt.Println(slice)
	fmt.Println(names)

	newSlice := append(slice, "New")
	fmt.Println(newSlice)
	newSlice[1] = "Changed 2"
	fmt.Println(newSlice)
	fmt.Println(slice)
	fmt.Println(names)

	// membuat slice dari awal
	newSlice2 := make([]string, 2, 5)
	newSlice2[0] = "Wildan"
	newSlice2[1] = "Akhmad"
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	newSlice2 = append(newSlice2, "Budi", "Santoso", "Eko")
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	newSlice2 = append(newSlice2, "Joko")
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	copySlice := make([]string, len(newSlice2), cap(newSlice2))
	copy(copySlice, newSlice2)
	fmt.Println(copySlice)
}