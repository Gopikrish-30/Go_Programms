package main

import (
    "fmt"
    "log"
    "net/rpc"
)

type Args struct {
    A, B int
}

func main() {
    client, err := rpc.Dial("tcp", "localhost:1234")
    if err != nil {
        log.Fatalf("dialing: %v", err)
    }
    defer client.Close()

    args := &Args{A: 7, B: 5}
    var reply int
    err = client.Call("Calculator.Add", args, &reply)
    if err != nil {
        log.Fatalf("call error: %v", err)
    }
    fmt.Printf("%d + %d = %d\n", args.A, args.B, reply)
}
