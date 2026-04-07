// An array has a fixed size. It is a ordered sequence of elements of the same type
// A slice, on the other hand, is a dynamically-sized, flexible view into the elements of an array.
// In practice, slices are much more common than arrays.

package main

import "fmt"

func main() {
	// fixed and can not grow -> vvi
	var marks [3]int

	marks[0] = 10
	marks[1] = 20
	marks[2] = 50

	fmt.Println(marks)

	// array literal
	res := [5]int{2, 3, 4, 5, 6}

	fmt.Println(res)
	fmt.Println(len(res))
}
