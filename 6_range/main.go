package main

import "fmt"

// range: used to iterate over data structures in go.
func main() {
	nums1 := []int{1, 2, 3, 4, 5}
	sum := 0
	for index, value := range nums1 {
		fmt.Println("index,value : ", index, value)
		sum += value
	}
	fmt.Println("sum of slice: ", sum)
}

/*Similary if iterating on maps:
 for key, value := range(maps) {
	}

*/

/*
// Similarly for strings:
for ind, ascii_val_of_char := range("golang"){
	//Will give each ascill value for the character and index of the string passed.
	}

	// Here ind: Unicode code point to rune
	// Starting byte of rune
*/
