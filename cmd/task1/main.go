package main

import (
	"fmt"
	"time"
)

func printNumbers(id int, n int){
	for i := 1; i <= n; i++{
		fmt.Printf("WORKER, %d: number %d\n", id, i)
		time.Sleep(200 * time.Millisecond)
	}
}

func main(){
	fmt.Println("Start lab1")
	 printNumbers(1, 5)
	 printNumbers(2, 5)
	 printNumbers(3, 5)
	 printNumbers(4, 5)
	 printNumbers(5, 5)
	fmt.Println("end lab1")
}


