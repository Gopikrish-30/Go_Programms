package Main 

import(
	"fmt"
	"net"
	"net/rpc"
)

type Calculator struct{}

func (c*Calculator) add(numbers 2[int], reply *int) error{
	*reply = numbers[0] + numbers[1]
	return nil
}

func Main(){
	
}
c