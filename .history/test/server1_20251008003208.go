package main

import(
	"net"
	"net/rpc"
)

type Calculator1 struct{}

func (c * Calculator1) Ftoc(number float32 , reply *float32) error{
	*reply = (number-32)*5/9
	return nil
}

func main() {
	rpc.Register(new(Calculator1))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}