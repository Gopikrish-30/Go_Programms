package main

import(
    "fmt"
    "net/rpc"
)

func main() {
    c,_:= rpc.Dial("tcp",":1234")
    number := int{5}
    var reply int
    c.Call("Calculator1.Add",number,&reply)
    fmt.Println("Result",reply)
}