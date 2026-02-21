package main

import(
	"net"
	"net/rpc"
)

type Calculator1 struct{}

func (c * Calculator1) Ftoc(number int , reply *int) error{
	*reply = (number-32)*5/9a
	return nil
}

func main() {
	rpc.Register(new(Calculator1))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}