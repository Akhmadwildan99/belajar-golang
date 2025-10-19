package main

import (
	"strings"
	"fmt"
)

func main()  {
	fmt.Println(strings.Contains("Akhmad Wildan", "Wildan"))
	fmt.Println(strings.Split("Akhmad Wildan", " "))
	fmt.Println(strings.ToLower("AKHMAD WILDAN"))
	fmt.Println(strings.ToUpper("akhmad wildan"))
	fmt.Println(strings.Trim("    Akhmad Wildan    ", " "))
	fmt.Println(strings.ReplaceAll("Akhmad Wildan", "Akhmad", "Eko"))
}