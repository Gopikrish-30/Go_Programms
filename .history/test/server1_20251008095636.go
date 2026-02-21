package main

import(
	"fmt"
	"rpc"
	"net/rpc"
)

type Calc struct{}

func (c *Calc) Add(num [2]int , reply *int) error{
	*reply = num
}