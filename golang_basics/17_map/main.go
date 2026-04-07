package main

import "fmt"

func main() {
	// maps are a built-in data type in Go that allows you to store and retrieve values based on a unique key. They are similar to dictionaries in other programming languages. A map is an unordered collection of key-value pairs, where each key is unique and maps to a specific value.
	// The syntax for declaring a map is as follows:
	// var myMap map[keyType]valueType
	// You can also use the make function to create a map:
	// myMap := make(map[keyType]valueType)
	ages := map[string]int{
		"Aylin": 25,
		"Ali":   30,
		"John":  35,
	}
	fmt.Println(ages)
	fmt.Println(ages["Aylin"])
	ages["Maya"] = 28 // add a new key-value pair to the map
	fmt.Println(ages, len(ages))

	// comma ok idiom is a common pattern in Go used to check if a key exists in a map. When you access a value from a map using a key, you can also retrieve a boolean value that indicates whether the key exists in the map or not. This is often referred to as the "comma ok" idiom because of the syntax used to retrieve both the value and the existence check.
	// The syntax for using the comma ok idiom is as follows:
	// value, ok := myMap[key]
	// Here, value will hold the value associated with the key if it exists in the map, and ok will be a boolean that is true if the key exists and false if it does not.
	age, ok := ages["Ali"]
	if ok {
		fmt.Println(ok) // Output: true
		fmt.Printf("Ali's age is %d\n", age)
	} else {
		fmt.Println(ok)
		fmt.Println("Ali's age not found")
	}

	delete(ages, "John") // remove a key-value pair from the map
	fmt.Println(ages)

	// make(map[K]V, [cap]) -> create a map with a specified capacity. The capacity is an optional parameter that can be used to optimize the performance of the map by preallocating memory for a certain number of key-value pairs. If you know in advance how many key-value pairs you will be storing in the map, specifying the capacity can help reduce the number of memory allocations and improve performance.
	// If you do not specify a capacity, the map will start with a default capacity and will automatically resize as needed when you add key-value pairs to it.
	// myMap := make(map[string]int, 10) // This creates a map with an initial capacity of 10 key-value pairs.
	// It's important to note that the capacity of a map is not a hard limit on the number of key-value pairs it can hold. The map will automatically resize as needed to accommodate additional key-value pairs, so you can add more than the initial capacity if necessary.
	// However, specifying an initial capacity can help improve performance by reducing the number of memory allocations and resizing operations that occur as you add key-value pairs to the map.
	// In general, if you have a good estimate of the number of key-value pairs you will be storing in the map, it's a good idea to specify the initial capacity to optimize performance. If you are unsure about the number of key-value pairs or if it can vary significantly, you can omit the capacity and let the map resize automatically as needed.

	var scores map[string]int        // declare a map variable without initializing it, nil map
	fmt.Println(scores, scores["a"]) // Output: map[] 0

	scores = make(map[string]int)    // initialize the map using the make function
	fmt.Println(scores, scores["a"]) // Output: map[] 0

	// maps are unordered, so the order of key-value pairs may not be the same as the order in which they were added to the map.
	// When you print a map, the key-value pairs may appear in a different order each time you run the program.
	// This is because maps in Go are implemented as hash tables, and the order of key-value pairs is determined by the hash function used to store
	// and retrieve values from the map. Therefore, it's important to remember that maps do not maintain any specific order of key-value pairs,
	// and you should not rely on the order when working with maps in Go.
	scores["math"] = 90
	scores["english"] = 85
	fmt.Println(scores, scores["math"], scores["english"]) // Output: map[english:85 math:90] 90 85

	users := map[string]string{
		"u1": "Aylin",
		"u2": "Ali",
		"u3": "John",
	}
	fmt.Println(users)

	delete(users, "u2") // remove a key-value pair from the map
	delete(users, "u4") // trying to delete a non-existent key will not cause an error, it will simply do nothing
	fmt.Println(users)

	value, exists := users["u5"]
	if exists {
		fmt.Printf("User u5 exists: %s\n", value)
	} else {
		fmt.Println("User u5 does not exist")
	}

	points := map[string]int{
		"a": 10,
		// valid value, but it can be confusing when checking for existence using the comma ok idiom,
		// as it will return false for both non-existent keys and keys with a value of 0.
		// To avoid this confusion, it's important to use the comma ok idiom to check for the existence of a key in the map,
		// rather than relying solely on the value returned by the map access.
		"b": 0,
	}
	fmt.Println("a", points["a"])
	fmt.Println("b", points["b"])
	fmt.Println("c", points["c"]) // Accessing a non-existent key will return the zero value for the value type, which is 0 for int, "" for string, etc.

	valB, okB := points["b"]
	fmt.Println("b", valB, okB) // Output: b 0 true - the key "b" exists in the map, but its value is 0

	valC, okC := points["c"]
	fmt.Println("c", valC, okC) // Output: c 0 false - the key "c" does not exist in the map, so it returns the zero value for int (0) and false for existence

	if val, ok := points["c"]; ok {
		fmt.Printf("Key exists with value: %d\n", val)
	} else {
		fmt.Println("Key does not exist")
	}

	// for ranege can be used to iterate over the key-value pairs in a map. When you use for range with a map, it provides both the key and the value of each element in the collection.
	// The syntax for using for range with a map is as follows:
	// for key, value := range myMap {
	//     // code to execute for each key-value pair
	// }
	prices := map[string]float64{
		"apple":  0.99,
		"banana": 0.59,
		"orange": 0.79,
	}
	totalPrice := 0.0
	for fruit, price := range prices {
		totalPrice += price
		fmt.Printf("The price of %s is %.2f\n", fruit, price)
	}
	fmt.Printf("Total price: %.2f\n", totalPrice)

	for item := range prices {
		fmt.Printf("Item: %s\n", item)
	}

	for _, price := range prices {
		fmt.Printf("Price: %.2f\n", price)
	}
}
