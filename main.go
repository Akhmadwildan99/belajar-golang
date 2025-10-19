package main

import (
	"belajar-golang/helper"
	"belajar-golang/database"
	"fmt"
)

func main() {
	result :=helper.SayGoodbye("Wildan")
	// helper.sayGoodBye("Eko") // error
	fmt.Println(result)
	fmt.Println("Application:", helper.Appplication)
	// fmt.Println(helper.version) // error

	databaseConnection := database.GetConnection()
	fmt.Println(databaseConnection)
}
