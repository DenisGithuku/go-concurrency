package main

import (
	"fmt"
	"time"
)

func sayHello() {
	fmt.Println("Hello from a goroutine!")
}

func main() {
	fmt.Println("Main function starts")
	go sayHello()
	time.Sleep(1 * time.Second)
	fmt.Println("Main function ends")
}
