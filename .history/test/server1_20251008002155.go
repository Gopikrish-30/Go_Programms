package main

import(
	"net"
	"net/rpc"
)

type Calculator1 struct{}

func (c * Calculator1) Square(number [2]int , reply *int) error{
	*reply = number[0] + number[1]
	return nil
}

func main() {
	rpc.Register(new(Calculator1))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}