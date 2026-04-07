package main

import "fmt"

type User struct {
	ID         int
	Name       string
	Email      string
	Age        int
	cardNumber string
}

func main() {
	// structs are a composite data type in Go that allows you to group together related fields to create a new type.
	// A struct is defined using the type keyword followed by the name of the struct and a list of fields enclosed in curly braces.
	// Each field in a struct has a name and a type, and you can access the fields of a struct using the dot notation.
	// Methods can also be defined on structs, allowing you to associate behavior with the data.
	// Fields and methods can have different visibility (exported or unexported) based on whether their names start with an uppercase letter (exported) or a lowercase letter (unexported).
	// Instance of a struct can be created using a struct literal, which is a concise way to initialize a struct with values for its fields.
	// Contruct literals can be used to create instances of a struct with specific values for its fields, and you can also use the new keyword to create a pointer to a struct instance.
	// Destructuring a struct allows you to extract specific fields from a struct instance and assign them to separate variables, making it easier to work with the data contained in the struct.
	// Destructoring can be done using the dot notation to access the fields of the struct and assign them to variables, or you can use a struct literal to create a new struct instance with only the fields you want to extract.
	// Contructor, Desctructor, and Factory functions are design patterns that can be used to create and manage instances of structs in Go.
	// A constructor function is a function that initializes a new instance of a struct and returns it, often used to set default values or perform any necessary setup for the struct.
	// A destructor function is a function that performs cleanup tasks when an instance of a struct is no longer needed, such as releasing resources or closing connections.
	// A factory function is a function that creates and returns instances of a struct based on certain parameters or conditions, allowing for more flexible and dynamic creation of struct instances.

	// Structs are useful for modeling real-world entities or complex data structures.
	// They allow you to create custom types that can have their own methods, making it easier to organize and manage your code.

	user := User{ID: 1, Name: "John Doe", Email: "john.doe@example.com", Age: 30, cardNumber: "1234-5678-9012-3456"}
	println("Name:", user.Name)
	println("age:", user.Age)
	println("card number:", user.cardNumber) // unexported field, not accessible outside the package, it works here because we are in the same package, but it will not work if we try to access it from another package

	// user.Name = "Jane Smith"
	user.cardNumber = "9876-5432-1098-7654" // this will not work if we try to access it from another package, because cardNumber is an unexported field

	println("updated card number:", user.cardNumber)

	u1 := User{ID: 1, Name: "John Doe", Email: "john.doe@example.com", Age: 30}
	fmt.Println(u1)

	u2 := User{
		Name: "Jane Smith",
	}
	fmt.Println("partial struct literal:", u2)

	u3 := new(User) // creates a pointer to a new User struct with zero values for all fields
	fmt.Println("pointer to struct:", u3)
	u3.Name = "Alice Johnson" // we can access the fields of the struct through the pointer using dot notation
	fmt.Println("pointer to struct with name:", u3)

	// Destructuring a struct
	name, email := user.Name, user.Email
	fmt.Println("Destructured Name:", name)
	fmt.Println("Destructured Email:", email)

	// Constructor function
	newUser := NewUser(2, "Bob Smith", "", 25)
	fmt.Println("New User:", newUser)

	// Factory function
	anotherUser := CreateUser("Charlie Brown", "charlie.brown@example.com")
	fmt.Println("Another User:", anotherUser)

	// methods on structs
	fmt.Println("Intro:", user.Intro())
	user.changeName("Jane Smith") // this will not change the original user struct because changeName is defined with a value receiver, it operates on a copy of the struct
	fmt.Println("After changeName:", user.Intro())
	user.Birthday() // this will modify the original user struct because Birthday is defined with a pointer receiver
	fmt.Println("After Birthday:", user.Intro())

}

func NewUser(id int, name string, email string, age int) User {
	return User{
		ID:    id,
		Name:  name,
		Email: email,
		Age:   age,
	}
}

func CreateUser(name string, email string) User {
	return User{
		Name:       name,
		Email:      email,
		Age:        0,                     // default age
		cardNumber: "0000-0000-0000-0000", // default card number
	}
}

// method value receivers are a way to define methods on struct types in Go.
// When you define a method with a value receiver, it means that the method operates on a copy of the struct value.
// This means that any changes made to the struct within the method will not affect the original struct outside of the method.
// Value receivers are typically used when you want to work with a copy of the struct or when the struct is small and copying it is not expensive in terms of performance.
func (u User) Intro() string {
	return fmt.Sprintf("Hi, I am %s and I am %d years old.", u.Name, u.Age)
}

func (u User) changeName(newName string) {
	u.Name = newName                                    // this will not change the original user struct because changeName is defined with a value receiver, it operates on a copy of the struct
	fmt.Printf("Inside changeName, name: %s\n", u.Name) // this will print the new name, but it does not affect the original user struct in main
}

// On the other hand, pointer receivers allow you to define methods that operate on a pointer to the struct.
// This means that any changes made to the struct within the method will affect the original struct outside of the method, as both the method and the caller are working with the same underlying data.
// Pointer receivers are often used when you want to modify the struct or when the struct is large and copying it would be expensive in terms of performance.
func (u *User) Birthday() {
	u.Age++

	fmt.Printf("Happy Birthday, %s! You are now %d years old.\n", u.Name, u.Age)
}
