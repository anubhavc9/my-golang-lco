package main

import "fmt"

func main() {
	fmt.Println("main()")
	two()
	one()

	// can't write functions inside functions
	// func two()  {
	// 	fmt.Println("two()")
	// }

	result := adder(4, 9)
	fmt.Println(result)

	proResult, text := adderProMax(34, 65, 12, 3, 1)
	fmt.Println(proResult, text)
}

// simple func with arguments & result type
func adder(val1 int, val2 int) int {
	return val1 + val2
}

// function with variables arguments
func adderProMax(values ...int) (int, string) {
	total := 0

	for _, val := range values {
		total += val
	}
	return total, ":2 values can be returned from a func"
}

func one() {
	fmt.Println("one()")
}

func two() {
	fmt.Println("two()")
}
