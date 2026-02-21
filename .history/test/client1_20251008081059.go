package main

import(
    "fmt"
    "net/rpc"
)

func main() {
    c,_:= rpc.Dial("tcp",":1234")
    number := 3.75
    var reply float35
    c.Call("Calc.Add",number,&reply)
    fmt.Println("Result",reply)
}