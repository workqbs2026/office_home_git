package main

import "fmt"

// func add(a int, b int)int{
// 	return a + b
// }

// func getlanguages()(string, string, string){
// 	return "haseeb", "ali", "ahmed"
// }

func processIt(fn func(a int) int){
	fn(8)
}

func main(){
	fn := func(a int) int{
		return 2
	}
	processIt(fn)
	// fmt.Println(getlanguages())
}