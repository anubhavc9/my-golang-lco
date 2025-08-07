package main

import (
	"fmt"
	"sort"
)

func main()  {
	fmt.Println("*** SLICES ***")

	var fruitList = []string{"apple","orange","mango"}
	fmt.Printf("Type of fruitList %T\n",fruitList)

	fruitList = append(fruitList, "banana","watermelon")
	fmt.Println("Appended fruitList:",fruitList)

	fmt.Println(fruitList[2:])
	fmt.Println(fruitList[2:4])

	// another way of making slices using "make()"
	highScores := make([]int,3)
	highScores[0] = 123
	highScores[1] = 235
	highScores[2] = 98

	fmt.Println(highScores)

	highScores = append(highScores, 54, 7345, 90)
	fmt.Println(highScores)

	sort.Ints(highScores)
	fmt.Println("Sorted Slice",highScores)
	fmt.Println(sort.IntsAreSorted(highScores))

	// how to remove a value from slices based on index
	var courses = []string{"reactjs","python","swift","ruby","kotlin"}
	fmt.Println(courses)
	index := 2
	courses = append(courses[:index],courses[index+1:]...)
	fmt.Printf("removed element at index %d\n",index)
	fmt.Println(courses)
}