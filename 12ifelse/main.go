package main

import "fmt"

func main()  {
	loginCount := 23;
	var result string
	
	if loginCount < 10 {
		result = "regular user"
	} else if loginCount > 10 {
		result = "super user"
	} else {
		result = "10 user"
	}

	fmt.Println(result)

	if num := 3; num < 10 {
		fmt.Println("num is less than 10")
	} else {
		fmt.Println("num is greater than 10")
	}
}