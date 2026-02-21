package main

import "fmt"

func main() {
	var num int
	fmt.Print("Enter a number: ")
	fmt.Scan(&num)

	rev := 0
	for num != 0 {
		rev = rev*10 + num%10
		num /= 10
	}

	fmt.Println("Reversed number:", rev)
}
