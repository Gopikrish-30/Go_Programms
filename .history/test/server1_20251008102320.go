package main

import(
	"net"
	"net/rpc"
)

type Calc struct{}

func (c *Calc) Mul(num [2]int , reply *int) error{
	*reply = num[0] * num[1]
	return nil
}

func main() {
	rpc.Register(new(Calc))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}


func (c *Calc) Max(num [2]int, reply *int) error {
    if num[0] > num[1] {
        *reply = num[0]
    } else {
        *reply = num[1]
    }
    return nil
}