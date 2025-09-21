package main

import (
	"flag"
	"fmt"
)

func main() {
	var passwordLength int
	flag.IntVar(&passwordLength, "length", 64, "Set the length of the password")
	flag.IntVar(&passwordLength, "l", 64, "Set the length of the password")

	flag.Parse()

	fmt.Println("Legnth: ", passwordLength)
}
