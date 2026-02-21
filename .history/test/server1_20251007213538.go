package main

import (
	"fmt"
	"net"
	"net/rpc"
)

type Calculator struct{}

func (c *Calculator) Add(numbers [2]int, reply *int) error {
	*reply = numbers[0] + numbers[1]
	return nil
}

func main() {
	// Create a new RPC server
	server := new(rpc.Server)
	server.Handle(new(Calculator))

	// Create a TCP listener on port 1234
	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println(err)
		return
	}

	// Start the RPC server
	go server.Serve(listener)

	// Connect to the RPC server
	client, err := rpc.Dial("tcp", "localhost:1234")
	if err != nil {
		fmt.Println(err)
		return
	}

	// Call the Add method on the server
	var result int
	err = client.Call("Calculator.Add", [2]int{1, 2}, &result)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(result)
}