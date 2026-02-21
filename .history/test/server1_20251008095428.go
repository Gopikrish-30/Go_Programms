package main

import(
	"fmt"
	"rpc"
	"net/rpc"
)

type Calc struct{}

func (c *Calc) Add(number int, reply *float64)