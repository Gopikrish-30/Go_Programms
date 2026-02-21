package main 
import(
	"fmt"
	"net/rpc"
)

func main() {
	c,_:= rpc.Dial("tcp",":1234")
	num := [2]int{3,5}
	var reply int
	c.Call("Calc.mul",num,&reply)
	fmt.Println("Res",reply)
}