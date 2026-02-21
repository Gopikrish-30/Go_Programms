package main

import (
	"fmt"
	"net/rpc"
)

func main() {
	client, _ := rpc.Dial("tcp", "localhost:1234")
	args := [2]int{5, 7}
	var reply int
	client.Call("Calculator.Add", args, &reply)
	fmt.Println("Result:", reply)
}
