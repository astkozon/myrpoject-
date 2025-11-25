package main

import (
	"fmt"
	"time"
)


func main(){
for i := 0; i < 100; i++{
	fmt.Printf("Goroutine X says hello:\t %d\n", i)
	time.Sleep(10 * time.Millisecond)
}
}