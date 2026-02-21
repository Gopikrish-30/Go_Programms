package main

import(
	"net"
	"net/rpc"
)

type calsi struct{}

func (c *calsi) Add(num [2]int , reply *int) error{
	*reply = num[0]+num[1]
	return nil
}

func main() {
	rpc.Register(new(calsi))
	listener,_:= net.Listen("tpc",":1234")
	rpc.Accept(listener)
}