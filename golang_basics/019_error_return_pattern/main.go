package main

import (
	"fmt"
	"log"
	"strconv"
)

func main() {
	// error handling is an important aspect of programming, and Go provides a simple and effective way to handle errors using the built-in error type.
	//  In Go, errors are treated as values, and functions that can encounter an error typically return an error value as the last return value.
	// The error type in Go is an interface that has a single method, Error(), which returns a string describing the error. 
	// When a function encounters an error, it can return an error value that implements the error interface,
	//  allowing the caller to check for and handle the error appropriately.
	// The convention in Go is to return an error as the last return value of a function,
	// and to use the built-in error type or custom error types that implement the error interface to provide more context about the error.
	// When calling a function that returns an error, you can check if the error is nil to determine if the operation was successful 
	// or if an error occurred. If the error is not nil, you can handle it accordingly, 
	// such as by logging the error, returning it to the caller, or taking corrective action.
	// Go does not have exceptions like some other programming languages, 
	// so error handling is typically done using explicit error values and checks, rather than relying on try-catch blocks or similar constructs. 
	// This approach promotes clear and explicit error handling in Go programs.

	// val, err := someFunction()
	// if err != nil {
	//     // handle the error
	//     fmt.Println("Error:", err)
	// } else {
	//     // use the value returned by the function
	//     fmt.Println("Value:", val)
	// }

	if err := run(); err != nil {
		log.Fatal(err)
	}
	
}

func run() error {
	input := "30"

	level, err := parseLevel(input)
	if err != nil {
		return err
	}
	fmt.Println("selected level:", level)
	return nil
}

func parseLevel(s string) (int, error) {
	// (value, error) is a common pattern in Go for functions that can return an error.
	// nil error -> success
	// non nil error -> failure
	n, err := strconv.Atoi(s) // Attempt to convert the string s to an integer. If the conversion fails, err will contain the error information.
	if err != nil {
		return 0, fmt.Errorf("invalid level: %s", s) // If there is an error during conversion, return 0 (or any default value) and the error.
	}

	if n < 1 || n > 5 {
		return 0, fmt.Errorf("level must be between 1 and 5: %s", s)
	}
	return n, nil // If the conversion is successful, return the converted integer and nil to indicate no error.
}