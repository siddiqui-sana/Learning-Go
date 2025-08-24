package main

import "fmt"

// Slices: Dynamic arrays ie not fixed sizes
func main() {
	//Creting slices ways: 1st way:
	var nums1 []int
	fmt.Println("var1: ", nums1)
	//2nd way
	var nums2 = make([]int, 3, 5) //function to create a slice of specific size params: type, size and capacity
	// nums2[3] = 1 -> Gives index out of range error
	//capacity: Max elements that can fit in the slice
	fmt.Println("nums2: ", nums2)
	//append: to add more elementst than the size of the slice.
	nums2 = append(nums2, 2)
	fmt.Println("nums2 after increase capacity: ", nums2)
	//When the capacity becomes less on appending the language automatically doubles the capacity

	//3rd way:
	nums3 := []int{}
	fmt.Println("nums3: ", nums3)

	//We can copy the slices using copy function. copy(dest, source)

	//Slice Operator:
	var nums4 = []int{1, 2, 3, 4}
	fmt.Println("sliced nums4: ", nums4[:2])

	//slices package provides multiple functions to work on slices.
	//We can create 2D slices too in same fashion

}
