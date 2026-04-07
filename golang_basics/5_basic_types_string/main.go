package main

import (
	"fmt"
	"strings"
)

func main() {
	firstName := "Aylin"
	lastName := "Usendzhikova"
	fullName := firstName + " " + lastName

	fmt.Println(fullName)

	fmt.Println(strings.ToUpper(fullName))

}
