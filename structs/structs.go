package main
import "fmt"

func main() {
	// Define a struct type named 'Person'
	type Person struct {
		Name string
		Age  int
	}
	// Create an instance of the Person struct
	p := Person{Name: "Alice", Age: 30}
	// Print the struct instance
	fmt.Println(p)
}