package main

import (
	"fmt"
	"net"
	"net/rpc"
)

type Calculator struct{}

func (c *Calculator) Add(args [2]int, reply *int) error {
	*reply = args[0] + args[1]
	return nil
}

func main() {
	rpc.Register(new(Calculator))
	listener, _ := net.Listen("tcp", ":1234")
	fmt.Println("Server running on port 1234...")
	rpc.Accept(listener)
}
