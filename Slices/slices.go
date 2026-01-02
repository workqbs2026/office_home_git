package main

import "fmt"

// import "reflect"

func main(){
	//slices bynamic arrays, automatically bhar jate hai array ke size
	//most used construct in go 
	// + usefull methods are alos can be find
	//UNINITIALIZE slice is nil value
	//make is a inbuild function


	// var nums []int
	// fmt.Println(nums == nil)
	// fmt.Println(len(nums))

	// var nums = make([]int, 2, 5)
	// fmt.Println(nums)
	// fmt.Println(nums == nil)

	//to check capacity, maximum numbers of element can fixed

	// fmt.Println(cap(nums))


	// nums :=[]int{}
	// nums = append(nums, 1)
	// nums = append(nums, 2)
	// nums = append(nums, 3)
	// nums = append(nums, 4)
	// nums = append(nums, 5)
	// nums = append(nums, 6)
	// nums = append(nums, 7)
	// nums = append(nums, 8)
	
	// nums[0] = 3
	// nums[1] = 5

	// fmt.Println(nums)
	// fmt.Println(cap(nums))
	// fmt.Println(len(nums))

	// var nums = make([]int, 0, 5)
	// nums = append(nums, 2)
	// var nums2 = make([]int, len(nums))

	// //copy funciton
	// copy(nums2, nums)

	// fmt.Println(nums, nums2)


	//slice operator
	
	// var nums = []int{1, 2, 3}

	// fmt.Println(nums[0:2])
	// fmt.Println(nums[:1])
	// fmt.Println(nums[2:])

	//slice or reflect
	// var nums1 = []int {1,2}
	// var nums2 = []int {1,2}

	// fmt.Println((reflect.DeepEqual(nums1, nums2)))
	

	//2D Slices

	var nums = [][]int{{1,2,3}, {4,5,6}}
	fmt.Println(nums)
}