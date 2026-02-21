package main

import(
    "fmt"
    "net/rpc"
)

func main() {
    c,_:= rpc.Dial("tcp",":1234")
    num := [2]int{3,9}
    var reply in
    c.Call("Calc.Add",num,&reply)
}