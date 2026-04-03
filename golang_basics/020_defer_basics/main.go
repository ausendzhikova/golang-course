package main

import(
	"fmt"
	"errors"
)

func main() {
	// defer is a powerful keyword in Go that allows you to schedule a function call to be executed after the surrounding function returns. 
	// The deferred function calls are executed in a last-in-first-out (LIFO) order,
	//  meaning that the most recently deferred function will be executed first when the surrounding function returns.
	// defer is often used for resource cleanup, 
	// such as closing files, releasing locks, or cleaning up any other resources that need to be released when a function finishes executing.
	// When you defer a function call, it will be executed regardless of how the surrounding function exits, whether it returns normally or panics. 
	// This makes defer a reliable way to ensure that necessary cleanup actions are performed even in the face of errors or unexpected conditions.

	// defer response.Body.Close() is a common pattern in Go when working with HTTP requests. 
	// When you make an HTTP request using the net/http package, you typically receive a response object that contains a Body field, which is an io.ReadCloser. 
	// This means that the response body is a stream of data that needs to be read and closed when you're done with it to free up resources.

	fmt.Println("Case 1: success")
	if err := doWork(true); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\nCase 2: fail early")
	if err := doWork(false); err != nil {
		fmt.Println("Error:", err)
	}
}

func doWork(success bool) error {
	// resource related work
	// start message -> resource acquired 
	// cleanup message -> resource released
	// defer can be used to ensure that the resource is released properly, even if an error occurs during the work.
	// For example, you might acquire a resource at the beginning of the function and then defer its release to ensure that it happens regardless of how the function exits.
	fmt.Println("start: resource acquired")

	// defer will gurantee this runs at the end of this function
	// both the paths
	// - success return -> defer will run after the work is done
	// - error return -> defer will run after the early return
	defer fmt.Println("cleanup: resource released")

	if !success {
		return errors.New("something went wrong. I am returning early")
	}

	fmt.Println("work: doing something important with the resource")
	fmt.Println("work: this work is done successfully")

	return nil	
}