package main

import(
    "fmt"
    "net/rpc"
)

func main() {
    c,_:= rpc.Dial("tcp",":1234")
    number := 5.31
    var reply floa
    c.Call("Calculator1.Ftoc",number,&reply)
    fmt.Println("Result",reply)
}