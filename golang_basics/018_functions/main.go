package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func SumAndProduct(a int, b int) (int, int) {
	sum := a + b
	product := a * b
	return sum, product
}

// named return values are a feature in Go that allows you to specify the names of the return values in the function signature. 
// This can make your code more readable and self-documenting, as it provides context about what each return value represents.
//  When you use named return values, you can simply use the return statement without specifying the values to return, 
// and Go will automatically return the current values of the named return variables.
func divide(a int, b int) (result int, aylin string) {
	result = a / b
	aylin = "This is a named return value example"
	return // This will return the current values of result and aylin
}

// variadic functions are functions that can accept a variable number of arguments. 
// In Go, you can define a variadic function by using an ellipsis (...) before the type of the last parameter in the function signature.
//  This allows you to pass any number of arguments of that type when calling the function.
func sumAll(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func main(){
	// This will cause a compile-time error because the add function expects int parameters, but string arguments are provided.
	// sum1 := add("10", "20") 
	// fmt.Println(sum1)
	fmt.Println(add(5, 10))

	sum, product := SumAndProduct(5, 10)
	fmt.Printf("Sum: %d, Product: %d\n", sum, product)

	// _ is a blank identifier in Go that is used to ignore a value that you don't need. 
	// When a function returns multiple values and you only care about some of them, you can use _ to ignore the ones you don't need.
	//  This is particularly useful when you want to call a function for its side effects or when you only need one of the returned values.
	_, onlyProduct := SumAndProduct(5, 10)
	fmt.Printf("Product: %d\n", onlyProduct)
	onlySum, _ := SumAndProduct(5, 10)
	fmt.Printf("Sum: %d\n", onlySum)

	result, message := divide(10, 2)
	fmt.Printf("Result: %d, Message: %s\n", result, message)

	sumOfNumbers := sumAll(1, 2, 3, 4, 5)
	fmt.Printf("Sum of all numbers: %d\n", sumOfNumbers)

	values := []int{10, 20, 30}
	sumOfSlice := sumAll(values...) // Use the ... operator to pass the slice as individual arguments to the variadic function
	fmt.Printf("Sum of slice: %d\n", sumOfSlice)

	// anonymous function is a function that does not have a name. 
	// In Go, you can define an anonymous function and assign it to a variable, 
	// or you can use it as an argument to another function. 
	// Anonymous functions are often used for short-lived operations 
	// or when you want to create a function on the fly without needing to reuse it elsewhere in your code.
	resultOfAnonymous := func(n int) int {
		return n * 2
	}
	fmt.Printf("Result of anonymous function: %d\n", resultOfAnonymous(5))

	// IIFEs (Immediately Invoked Function Expressions) are a common pattern in Go where you define and immediately call an anonymous function. 
	// This is often used to create a new scope for variables or to execute some code without polluting the surrounding scope.
	func() {
		fmt.Println("This is an IIFE (Immediately Invoked Function Expression)")
	}()

	resultOfIIFE := func(a int, b int) int {
		return a * b
	}(5, 10) // This will immediately invoke the anonymous function with the arguments 5 and 10
	fmt.Printf("Result of IIFE: %d\n", resultOfIIFE)
}
