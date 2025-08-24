package main

import "fmt"

func add(a int, b int) int { // can also write as add(a,b int) so both params are of type int.
	return a + b
}

// We can return multiple values from a function we just need to wrap the type of each value being returned inside a ()
func getLanguages() (string, string, string) {
	return "java", "js", "ts"
}

func calculateSum() func(a, b int) int { // Thats how we mention function as retunr type of a function.
	return func(a, b int) int {
		return a + b
	}
}

func main() {
	sum := add(1, 2)
	fmt.Println("sum: ", sum)

	l1, l2, l3 := getLanguages()
	fmt.Println("languages returned: ", l1, l2, l3)

	// if suppose we dont want to use some value we can just place _ while geting the values in variables.
	// Functions are first class citizens i.e. they can be passed as param to other function and also can be returned by a function.

	fn := calculateSum()
	fmt.Println(fn(5, 6))
}

// There are variadic functions, where we use concept of spread or destructuring like in Javascript to recieve or send n number of params.
