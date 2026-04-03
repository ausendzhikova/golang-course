package main

import "fmt"

func main(){
	// slices are a powerful and flexible data type in Go, use to work with sequence of typed data
	// common collection type 
	// dynamic and can grow
	// []type{...}
	results := []string{"Aylin", "Ali", "John"}
	fmt.Println(results, results[0], results[len(results)-1])

	results[1] = "Maya"
	fmt.Println(results)

	var nums []int
	nums = append(nums, 10)
	nums = append(nums, 20, 30)
	fmt.Println(nums)

}
