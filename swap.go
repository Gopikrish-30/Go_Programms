package main

import "fmt"

func main() {
	a := 10
	b := 20

	fmt.Printf("Before swap: a = %d, b = %d", a, b)

	a, b = b, a

	fmt.Printf("After swap:  a = %d, b = %d", a, b)
}
