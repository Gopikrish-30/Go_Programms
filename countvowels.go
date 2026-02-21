package main

import (
	"fmt"
	"strings"
)

func main() {
	var str string
	fmt.Print("Enter a string: ")
	fmt.Scanln(&str)

	str = strings.ToLower(str)
	count := 0

	for _, ch := range str {
		if ch == 'a' || ch == 'e' || ch == 'i' || ch == 'o' || ch == 'u' {
			count++
		}
	}

	fmt.Println("Number of vowels:", count)
}
