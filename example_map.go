package main

import "fmt"

func main() {
	book := make(map[string]string)
	book["title"] = "Learning Go"
	book["author"] = "Wildan Akhmad"
	book["ups"] = "Ups, salah tipe data"

	fmt.Println(book)
	fmt.Println(book["title"])
	fmt.Println(book["author"])
	fmt.Println(book["ups"])

	delete(book, "ups")

	fmt.Println("====== After delete ======")
	fmt.Println(book)
}