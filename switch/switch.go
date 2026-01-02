package main

import "fmt"
//import "time"

func main() {
	// i := 3
	// switch i {
	// case 1:
	// 	fmt.Println("one")
	// case 2:
	// 	fmt.Println("two")
	// case 3:
	// 	fmt.Println("three")
	// default:
	// 	fmt.Println("default")
	// }

	// switch time.Now().Weekday(){
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("It's Weekend")
	// default:
	// 	fmt.Println("It's WorkDay")
	// }


	//type switch
	whoAmI := func(i interface{}){
		switch i.(type){
		case int:
			fmt.Println("It's an integer")
		case string:
			fmt.Println("It's a String")
		case bool:
			fmt.Println("It's a boolean")
		default:
			fmt.Println("other")
		}
	}

	whoAmI(true)
}