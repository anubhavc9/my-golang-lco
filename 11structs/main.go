package main

import "fmt"

func main()  {
	fmt.Println("*** STRUCTS ***")
	// Similar to classes in Java/C++ but there is no concept of inheritance in GoLang

	anubhav := User{"Anubhav","anubhavc9@gmail.com",true,25}
	fmt.Println(anubhav)

	fmt.Printf("Details of user: %+v\n",anubhav)
	fmt.Println(anubhav.Email)
}

// starts with capital letter as we want it to be public
type User struct{
	Name	string
	Email	string
	Status	bool
	Age		int
}