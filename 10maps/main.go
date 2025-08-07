package main

import "fmt"

func main()  {
	fmt.Println("*** MAPS ***")

	ages := make(map[string]int)
	// adding key-value pairs to map
	ages["brad pitt"] = 50
	ages["tom cruise"] = 52
	ages["will smith"] = 48

	fmt.Println(ages)
	fmt.Println(ages["tom cruise"])

	// remove a key value pair from a map
	delete(ages, "tom cruise")
	fmt.Println(ages)

	// looping through a map
	for key, value := range ages{
		fmt.Printf("Key: %v, Value: %v\n", key, value)
	}
}