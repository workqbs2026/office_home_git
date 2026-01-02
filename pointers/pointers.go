package main

import "fmt"

//by value unm pass ya copy huia, ya iski eik dinting copy hugae yahan pe

// func changeNum(num int){
// 	num = 5
// 	fmt.Println("Inside changeNum:", num)
// }



//by refrence

func changeNum(num * int){
	*num = 5
	fmt.Println("Inside changeNum:", *num)
}
func main(){
	num := 1
	changeNum(&num)
	fmt.Println("After changeNum in main:", num)
}