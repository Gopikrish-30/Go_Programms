package main 
import(
	"fmt"
	"net/rpc"
)

func main() {
	c,_:= rpc.Dial("tcp",":1234")
	numbers := 5
	var reply int
	c.Call("Calculator.Square",5,&reply)
	fmt.Println("Add",reply)
}