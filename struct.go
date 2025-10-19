package main

import "fmt"

type HasName interface {
	GetName() string
}

type Person struct {
	Name, City string
	Age  int
}

type Animal struct {	
	Name, Type string	
	Age  int
}

func (p Person) GetName() string {
	return p.Name
}

func (a Animal) GetName() string {
	return a.Name
}

func SayHello(hasName HasName) {
	fmt.Println("Hello", hasName.GetName())
}

func main() {

	wildan := Person{
		Name: "Akhmad Wildan",
		City: "Jakarta",
		Age:  24,
	}

	fmt.Println(wildan)
	fmt.Println(wildan.Name)
	fmt.Println(wildan.Age)
	fmt.Println(wildan.City)

	SayHello(wildan)

	var ali Person
	ali.Name = "Ali"
	ali.City = "Bandung"
	ali.Age = 30

	fmt.Println(ali)
	fmt.Println(ali.Name)
	fmt.Println(ali.Age)
	fmt.Println(ali.City)


	goat := Animal{}
	goat.Name = "Kambing"
	goat.Type = "Herbivora"
	goat.Age = 2

	fmt.Println(goat)
	fmt.Println(goat.Name)
	fmt.Println(goat.Type)
	fmt.Println(goat.Age)

	SayHello(goat)
}