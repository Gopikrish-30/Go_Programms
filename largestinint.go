package main

import "fmt"

func main() {
	var n int
	fmt.Print("Enter the number of elements: ")
	fmt.Scan(&n)

	arr := make([]int, n)
	fmt.Println("Enter the elements:")
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}

	largest := arr[0]
	for i := 1; i < n; i++ {
		if arr[i] > largest {
			largest = arr[i]
		}
	}

	fmt.Println("Largest number:", largest)
}
