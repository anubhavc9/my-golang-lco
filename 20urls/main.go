package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https://loc.dev:3000/learn?coursename=reactjs&paymentid=onfdosn241"

func main() {
	fmt.Println("Handling URLs in GoLang")
	fmt.Println("url:", myurl)

	// parsing the URL
	result, err := url.Parse(myurl)
	if err != nil {
		panic(err)
	}
	fmt.Println("Scheme:", result.Scheme)
	fmt.Println("Host:", result.Host)
	fmt.Println("Path:", result.Path)
	fmt.Println("Port:", result.Port())
	fmt.Println("Query Params:", result.RawQuery)

	qparams := result.Query()
	// fmt.Println("query params", qparams)
	for key, value := range qparams {
		fmt.Println(key, value)
	}

	// construct URL from parts
	partsOfUrl := &url.URL{
		Scheme:  "https",
		Host:    "lco.dev",
		Path:    "/tutcss",
		RawPath: "user=anubhav",
	}
	anotherURL := partsOfUrl.String()
	fmt.Println(anotherURL)
}
