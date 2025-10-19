package main

import (
	"errors"
	"fmt"
)

func Pembagian(angka1, angka2 int) (int, error) {
	if angka2 == 0 {
		return 0, errors.New("Tidak bisa melakukan pembagian dengan angka nol")
	}
	result := angka1 / angka2
	return result, nil
}

func main() {
	hasil, err := Pembagian(10, 0)
	if err != nil {
		fmt.Println("Error:", err.Error())
	} else {
		fmt.Println("Hasil Pembagian:", hasil)
	}

	hasil, err = Pembagian(10, 2)
	if err != nil {
		fmt.Println("Error:", err.Error())
	} else {
		fmt.Println("Hasil Pembagian:", hasil)
	}
}
