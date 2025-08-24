package main

import "fmt"

func main() {
	// Array length always specified and its type.
	var nums [4]int //Declaring the size and type.
	fmt.Println(len(nums), nums)
	nums[0] = 1
	fmt.Println(nums[0])

	//How to add elements to array while declaring it.
	var numbers = [4]int{1, 2, 3, 4}
	fmt.Printf("numbers: %v", numbers)

	//Using shorthand way
	nums_shorthand := [4]int{1, 2, 3, 4}
	fmt.Println("nums_shorthand: ", nums_shorthand)

	//2D Array:
	var nums_2d = [3][3]int{{1, 2, 3}, {1, 2, 3}, {1, 2, 3}}
	fmt.Println("nums_2d: ", nums_2d)
}
