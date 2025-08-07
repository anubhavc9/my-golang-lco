package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the rating for your dinner between 1 to 5:")

	input,_ := reader.ReadString('\n')
	fmt.Println("Thanks for rating ",input)
	
	numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil{
		fmt.Println(err)
	} else{
		fmt.Println("Added 1 to your rating, ",numRating+1)
	}
}