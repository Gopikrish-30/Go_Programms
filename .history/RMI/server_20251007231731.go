package main

import(
	"fmt"
	"net"
	"net/rpc"
)

type Calculator struct{}

func (c *Calculator) Add(numbers [2]int , reply *int) error{
	*reply = numbers[0] + numbers[1]
	return nil
}

func main() {
	rpc.Register(new(Calculator))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}