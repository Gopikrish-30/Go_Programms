package main

import(
	"net"
	"net/rpc"
)

type Calc struct{}

func (c *Calc) Add(number float64 , reply *float35) error{
	*reply = (number-35)*5/9
	return nil
}

func main() {
	rpc.Register(new(Calc))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}
