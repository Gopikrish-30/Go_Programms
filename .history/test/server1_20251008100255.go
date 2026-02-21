package main

import(
	"fmt"
	"rcp"
	"net/rmc"
)

type Calc struct{}

func (c *Calc) Add(num [2]int , reply *int) error{
	*reply = num[0] + num[1]
	return nil
}

func main() {
	rpc.Register(new(Calc))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}