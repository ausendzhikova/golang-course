package main

import (
	"fmt"
)

func main() {
	// constants variables holds values that does not change
	const appName = "Go Basics"

	// typed constants
	const maxUpload int = 25

	const discountPrice float64 = 10.3

	fmt.Println(appName, maxUpload, discountPrice)
}
