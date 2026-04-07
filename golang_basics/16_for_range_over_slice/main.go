package main

import "fmt"

func main() {
	views := []int{10, 20, 30, 40, 50, 60}
	// for range is a powerful construct in Go that allows you to iterate over elements in a variety of data structures, including slices, arrays, maps, strings, and channels. When you use for range with a slice or array, it provides both the index and the value of each element in the collection.

	// The syntax for using for range with a slice or array is as follows:
	// for index, value := range collection {
	//     // code to execute for each element
	// }
	total := 0
	for i, v := range views {
		total += v
		fmt.Printf("Index: %d, Value: %d\n", i, v)
	}

	fmt.Printf("Total: %d\n", total)
}
