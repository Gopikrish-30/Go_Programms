package main 
import(
	"fmt"
	"net/rpc"
)

func main() {
	c,_:= rpc.Dial("tcp",":1234")
	numbers := [2]int{8,9}
	var reply int
	c.Call("Calculator.Add",numbers,&reply)
	fmt.Println("Add",reply)
}