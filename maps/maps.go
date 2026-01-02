package main
//Maps -> hashgofm tables, JS Object,Python dictionary
import "fmt"
func main(){
	//fmt.Println("hello")
	//creating maps
				// [KEY]  VALUE
	// m := make(map[string]int)

	//Setting an element
	//[KEY]   =  VALUE
 	// m["age"] = 30
	// m["price"] = 50

	//getting an element
	// fmt.Println(m["name"], m["area"])

	//IMP: If key does not exist in the map then it return empty value
	// ageMap := make(map[string]int)
	// ageMap["age"] = 30
	// fmt.Println(ageMap["age"])
	// fmt.Println(len(ageMap))

	//delete

	// delete(m, "price")
	// clear(m)

	//another way for map
	// m := map[string]int{"price": 40, "phones": 3}
	// fmt.Println(m)

// 	m := map[string]int{"price": 40, "phones": 3}
// //value,there 
// 	K, ok := m["price"]

// 	fmt.Println(K)

// 	if ok {
// 		fmt.Println("All ok")
// 	}else {
// 		fmt.Println("Not All Ok")
// 	}

	m1 := map[string]int{"price": 40, "phones": 3}
	m2 := map[string]int{"price": 40, "phones": 3}

	fmt.Println(m1, m2)
} 
