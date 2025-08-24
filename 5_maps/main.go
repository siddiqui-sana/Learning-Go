package main

import "fmt"

func main() {
	//Use make function to create map.
	m := make(map[string]int)
	m["one"] = 1
	m["two"] = 2
	fmt.Println("map[two]: ", m["two"])

	//When a key that does not exist on the map is tried to be fetched it returns zero value(corresponding to the type of values in the map.)
	fmt.Println("map[zero] the key does not exist: ", m["zero"])
	//length of map
	fmt.Println("map length: ", len(m))

	//delete key pair from map:
	delete(m, "two")
	fmt.Println("map updated after delete: ", m)

	//To empty the map -> clear()
	// clear(m)
	// fmt.Println("map updated after clear: ", m)

	val, ok := m["one"]
	if ok {
		fmt.Println("all ok and val is: ", val)
	} else {
		fmt.Println("val not found")
	}

	//To check for equality of maps and many other map related function we have packege "maps"
	// suppose m1 and m2 are two maps. So to check if they are equal: maps.Equal(m1,m2)

}
