package main

import "fmt"

func main() {
	fmt.Println("*** STRUCTS ***")
	// when funcs are used inside structs, they are called methods

	anubhav := User{"Anubhav", "anubhavc9@gmail.com", true, 25}
	fmt.Println(anubhav)
	fmt.Printf("Details of user: %+v\n", anubhav)
	fmt.Println(anubhav.Email)
	anubhav.GetStatus()
	anubhav.NewMail()

	fmt.Println("Pass by value. Original email is unchanged", anubhav.Email)
}

// starts with capital letter as we want it to be public
type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func (u User) GetStatus() {
	fmt.Println("user status is:", u.Status)
}

func (u User) NewMail() {
	u.Email = "test@go.dev"
	fmt.Println("email changed to:", u.Email)
}
