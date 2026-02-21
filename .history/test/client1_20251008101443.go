package main 
import(
	"fmt"
	"net/rpc"
)

func main() {
	c,_:= rpc.Dial("tcp",":1234")
	num := 
	var reply int
	c.Call("Calc.Square",num,&reply)
	fmt.Println("Res",reply)
}