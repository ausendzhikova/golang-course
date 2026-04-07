package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	N := 10
	sum := 0
	for i := 1; i <= N; i++ {
		sum += i
		fmt.Print(sum) // print on the same line
		if i != N {
			fmt.Print(",")
		}
	}

	fmt.Println() // new line print
	fmt.Println(sum)
}
