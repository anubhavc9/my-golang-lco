package main

import "fmt"

func main() {
	// lines or functions starting with defer runs at the very end of the function
	// in LIFO order (Last In First Out)

	defer fmt.Println("World")
	defer fmt.Println("One")
	defer fmt.Println("Two")
	fmt.Println("Hello")
	myDefer()
}

func myDefer() {
	for i := 1; i <= 5; i++ {
		defer fmt.Println(i)
	}
}
