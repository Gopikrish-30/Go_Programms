// server.go
package main

import (
	"fmt"
	"net"
	"net/rpc"
)

type Calculator struct{}


func (c *Calculator) Add(args [2]int, reply *int) error {
	*reply = args[0] + args[1]
	return nil
}
func main() {
	calc := new(Calculator)
	rpc.Register(calc)
	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		panic(err)
	}
	fmt.Println("RPC server listening on port 1234")
	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go rpc.ServeConn(conn)
	}
}
