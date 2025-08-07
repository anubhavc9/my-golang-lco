package main

import "fmt"

// public variables must start with capital letter
const LoginToken string = "sdongeribibagnkjnsd";

func main()  {
	// STLYES OF DECLARING VARIABLES
	
	// METHOD #1
	var username string = "Anubhav"
	fmt.Println(username)
	fmt.Printf("variable is of type %T\n\n",username)

	var isLoggedIn bool = false
	fmt.Println(isLoggedIn)
	fmt.Printf("variable is of type %T\n\n",isLoggedIn)

	var score int = 7
	fmt.Println(score)
	fmt.Printf("variable is of type %T\n\n",score)

	var smallFloat float32 = 23.5344234534534
	fmt.Println(smallFloat)
	fmt.Printf("variable is of type %T\n\n",smallFloat)

	// default variable value
	var uninitVar int
	fmt.Println(uninitVar)
	fmt.Printf("variable is of type %T\n\n",uninitVar)

	// METHOD #2 - implicit way of declaring variables
	var website = "amazon.in"
	fmt.Println(website)
	fmt.Printf("variable is of type %T\n\n",website)

	// METHOD #3 - "no var" style
	numberOfUsers := 300
	fmt.Println(numberOfUsers)
	fmt.Printf("variable is of type %T\n\n",numberOfUsers)

	fmt.Println("public variable",LoginToken)
}