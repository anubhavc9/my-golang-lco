package main

import "fmt"

func main()  {
	var fruitList [4]string
	fruitList[0] = "apple"
	fruitList[1] = "mango"
	fruitList[3] = "orange"

	fmt.Println("\nfruitList:-",fruitList)
	fmt.Println("\nLength:-",len(fruitList))

	var vegList = [3]string{"beans","bottle gourd","mushroom"}
	fmt.Println(vegList)
}