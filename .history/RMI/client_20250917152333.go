package main

import (
	"fmt"
	"net/rpc"
)

func main() {
	client, err := rpc.Dial("tcp", "localhost:1234")
	if err != nil {
		panic(err)
	}

	args := [2]int{10, 20}
	var reply int
	err = client.Call("Calculator.Add", args, &reply)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Result of add(%d, %d): %d\n", args[0], args[1], reply)
}
