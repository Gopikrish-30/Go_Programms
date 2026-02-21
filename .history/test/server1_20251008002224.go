package main

import(
	"net"
	"net/rpc"
)

type Calculator1 struct{}

func (c * Calculator1) Square(number [1]int , reply *int) error{
	*reply = number * number
	return nil
}

func main() {
	rpc.Register(new(Calculator1))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}