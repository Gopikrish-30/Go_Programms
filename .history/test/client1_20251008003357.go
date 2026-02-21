package main

import(
    "fmt"
    "net/rpc"
)

func main() {
    c,_:= rpc.Dial("tcp",":1234")
    number := 9
    var reply float32
    c.Call("Calculator1.Ftoc",number,&reply)
    fmt.Println("Result",reply)
}