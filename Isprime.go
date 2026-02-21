package main

import (
	"fmt"
	"math"
)

func isprime(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i <= int(math.Sqrt(float64(n))); i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}
func main() {
	var num int
	fmt.Scan(&num)
	if isprime(num) {
		fmt.Println(num, "is prime")

	} else {
		fmt.Println(num, "is not prime")
	}
}
