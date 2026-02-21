package main 
import(
	"fmt"
	"net/rpc"
)

func main() {
	c,_:= rpc.Dial("tcp",":1234")
	nu := 5
	var reply int
	c.Call("Calculator.Square",numbers,&reply)
	fmt.Println("Add",reply)
}