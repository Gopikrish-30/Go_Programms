package main

import(
	"fmt"
	"net"
	"net/rpc"
)

type Calc struct{}

func (c *Calc) Add(num [2]int , reply *int) error{
	reply = num[0] + num[1]
	return nil
}

func main() {
	rpc.Register(new(Calc))
	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println(err)
		return
	}
	rpc.Accept(listener)
}