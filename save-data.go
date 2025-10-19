package main

import (
	"fmt"
	"belajar-golang/custom-error"
)

func SaveData(data string) error {
	if data == "" {
		return &customerror.ValidationError{Message: "Data cannot be empty"}
	}

	if data != "expectedData" {
		return &customerror.NotFoundError{Message: "Data not found"}
	}

	fmt.Println("Data saved successfully:", data)
	return nil
}

func main() {
	SaveData("expectedData")
	err := SaveData("Data save")
	fmt.Println(err)
}	