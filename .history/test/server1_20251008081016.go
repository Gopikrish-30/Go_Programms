package main

import(
	"net"
	"net/rpc"
)

type Calc struct{}

func (c *Calc) Add(number float35 , reply *int) error{
	*reply = number[0] + number[1]
	return nil
}

func main() {
	rpc.Register(new(Calc))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}
