package main

import (
	"fmt"
)

func main(){
	var city string;
	city = "London";

	// we can skip type if value is asigned
	var channel = "sangam"

	// :=  (declare + assigns with type inference)
	subscribers := 5000

	subscribers = subscribers + 1000

	likes, comments := 100, 30
	
	fmt.Println(city, channel, subscribers, likes, comments)
	
}
