package main

import(
	"net"
	"net/rpc"
)

type Calc struct{}

func (c *Calc) Square(num int , reply *int) error{
	*reply = num**num
	return nil
}

func main() {
	rpc.Register(new(Calc))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}