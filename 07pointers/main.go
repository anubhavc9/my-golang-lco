package main

import "fmt"

func main()  {
	fmt.Println("Pointers")

	// var ptr *int
	// fmt.Println("The default value of pointer is",ptr)

	myNumber := 23
	var ptr = &myNumber

	fmt.Println("memory address of myNumber",ptr);
	fmt.Println("value pointed by ptr",*ptr);

	*ptr = *ptr + 2
	fmt.Println("new value of myNumber",myNumber)
}