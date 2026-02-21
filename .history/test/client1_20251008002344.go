package main

import(
    "fmt"
    "net/rpc"
)

func main() {
    c,_:= rpc.Dial("tcp",":1234")
    number := t{5}
    var reply int
    c.Call("Calculator1.Square",number,&reply)
    fmt.Println("Result",reply)
}