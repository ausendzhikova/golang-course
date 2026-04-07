package main

import "fmt"

func main() {
	// len and cap are built-in functions in Go that are used to determine the length and capacity of slices, arrays, and channels.

	// len returns the number of elements in a slice, array, or channel.
	// cap returns the total capacity of a slice, which is the number of elements it can hold before needing to be resized.

	scores := make([]int, 0, 5)           // create a slice with length 0 and capacity 5
	fmt.Println("Length:", len(scores))   // Output: Length: 0
	fmt.Println("Capacity:", cap(scores)) // Output: Capacity: 5
	// When you append elements to a slice, if the length exceeds the capacity, Go will automatically create a new underlying array with a larger capacity and copy the existing elements to it.
	scores = append(scores, 100)
	fmt.Println("After appending 100:", scores)
	scores = append(scores, 10, 20, 30)
	fmt.Println("After appending 10, 20, 30:", scores)
	fmt.Println("Length after appending:", len(scores))   // Output: Length after appending: 4
	fmt.Println("Capacity after appending:", cap(scores)) // Output: Capacity after appending: 5
	// if in case we are exceeding the capacity of the slice, Go will automatically resize the underlying array to accommodate the new elements. The new capacity is typically doubled to minimize future resizing operations.
	scores = append(scores, 45, 55) // This will exceed the initial capacity of 5
	fmt.Println("After appending 45, 55:", scores)
	fmt.Println("Length after appending:", len(scores))   // Output: Length after appending: 6
	fmt.Println("Capacity after appending:", cap(scores)) // Output: Capacity after appending: 10

	res := make([]int, 3)              // create a slice with length 3 and capacity 3
	fmt.Println("Length:", len(res))   // Output: Length: 3
	fmt.Println("Capacity:", cap(res)) // Output: Capacity: 3
	fmt.Println(res)                   // Output: [0 0 0] - the slice is initialized with zero values

	todos := []string{"Do youtube", "workout every day"}
	more := []string{"learn Go"}

	//... -> spread operator
	todos = append(todos, more...) // This will append the elements of the 'more' slice to the 'todos' slice
	fmt.Println(todos)             // Output: [Do youtube workout every day learn Go]

}
