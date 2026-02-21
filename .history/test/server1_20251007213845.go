package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
)

// Args holds the two integers to add.
type Args struct {
	A, B int
}

type Calculator struct{}

// Add adds two integers from Args and stores the result in reply.
func (c *Calculator) Add(args *Args, reply *int) error {
	*reply = args.A + args.B
	return nil
}

func main() {
	calc := new(Calculator)
	if err := rpc.Register(calc); err != nil {
		log.Fatalf("rpc register error: %v", err)
	}

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}

	fmt.Println("RPC server listening on :1234")
	rpc.Accept(listener)
}
