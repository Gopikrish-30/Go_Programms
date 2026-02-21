package main

import(
	"net"
	"net/rpc"
)

type Calc struct{}

func (c *Calc) Max(num [2]int, reply *int) error {
    if num[0] > num[1] {
        *reply = num[0]
    } else {
        *reply = num[1]
    }
    return nil
}

func main() {
	rpc.Register(new(Calc))
	listener,_:= net.Listen("tcp",":1234")
	rpc.Accept(listener)
}


// ...existing code...

func (c *Calc) Factorial(num int, reply *int) error {
    if num < 0 {
        return fmt.Errorf("factorial not defined for negative numbers")
    }
    
    result := 1
    for i := 2; i <= num; i++ {
        result *= i
    }
    *reply = result
    return nil
}

// ...existing code...

