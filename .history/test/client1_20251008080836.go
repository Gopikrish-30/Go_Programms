package main

import(
    "fmt"
    "net/rpc"
)

func main() {
    c,_:= rpc.Dial("tcp",":1234")
    number := [2]int{3,9}
    var reply int
    c.Call("Calc.Add",number,&reply)
    fmt.Println("Result",reply)
}