package main

import "fmt"

func main() {
	// days := []string{"Sun", "Mon", "Wed", "Fri", "Sat"}

	// for i := 0; i < len(days); i++ {
	// 	fmt.Println(days[i])
	// }

	// for i := range days {
	// 	fmt.Println(days[i])
	// }

	// for index, day := range days {
	// 	fmt.Println(index, day)
	// }

	// for _, day := range days {
	// 	fmt.Println(day)
	// }

	rogueValue := 1
	for rogueValue < 10 {
		if rogueValue == 2 {
			goto lco
		}
		if rogueValue == 5 {
			break
		}
		fmt.Println("value is", rogueValue)
		rogueValue++
	}

lco:
	fmt.Println("go-to keyword used")
}
