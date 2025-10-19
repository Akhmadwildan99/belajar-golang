package main

import (
	"flag"
	"fmt"
)

func main() {
	host := flag.String("host", "localhost", "Database host")
	username := flag.String("username", "root", "Database username")
	password := flag.String("password", "root", "Database password")

	flag.Parse()

	fmt.Println("Host:", *host)
	fmt.Println("Username:", *username)
	fmt.Println("Password:", *password)

}