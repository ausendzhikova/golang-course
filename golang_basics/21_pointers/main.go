package main

import "fmt"

func main() {
	// pointers are a fundamental concept in programming that allow you to work with memory addresses directly.
	// A pointer is a variable that holds the memory address of another variable.
	// In Go, you can declare a pointer using the * operator, and you can get the memory address of a variable using the & operator.

	// Pointers are useful for several reasons:
	// 1. They allow you to modify the value of a variable from within a function. When you pass a pointer to a function, you are passing the memory address of the variable, which allows the function to modify the original variable.
	// 2. They can help improve performance by avoiding unnecessary copying of large data structures. Instead of passing a large struct by value, you can pass a pointer to it, which is more efficient.
	// 3. They enable dynamic memory allocation, allowing you to create data structures that can grow or shrink in size at runtime.

	// However, it's important to use pointers carefully, as they can lead to issues such as null pointer dereferences or memory leaks if not managed properly.
	// In Go, the garbage collector helps manage memory, but it's still important to be mindful of how you use pointers to avoid unintended consequences.

	// &x -> gives the memory address of x (makes a pointer to x)
	// *p -> gives the value at the memory address stored in p (dereferencing) - go to that address and read/write the value there

	// Example:
	var x int = 10
	var p *int = &x // p is a pointer to x
	fmt.Println(*p) // prints 10, dereferencing p gives the value of x

	score := 10
	fmt.Println("Before adding score:", score)
	addScore(score)
	fmt.Println("After adding score:", score) // score will still be 10, because addScore is modifying a copy of score, not the original variable

	fmt.Println("\nUsing pointer to modify score:")
	fmt.Println("Before adding score with pointer:", score)
	addScoreWithPointer(&score)                            // pass the memory address of score to the function
	fmt.Println("After adding score with pointer:", score) // score will be modified to 20, because addScoreWithPointer modifies the original variable through the pointer
}

func addScore(score int) {
	score += 10
	fmt.Println("Inside addScore, score:", score) // this will print 20, but it does not affect the original score variable in main
}

func addScoreWithPointer(score *int) {
	*score += 10                                              // dereference the pointer to modify the original variable
	fmt.Println("Inside addScoreWithPointer, score:", *score) // this will print the modified score value
}
