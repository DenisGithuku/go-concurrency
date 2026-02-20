package main

import (
	"fmt"
	// "time"
)

// func sayHello() {
// 	fmt.Println("Hello from a goroutine!")
// }

// func main() {
// 	fmt.Println("Main function starts")
// 	go sayHello()
// 	time.Sleep(1 * time.Second)
// 	fmt.Println("Main function ends")
// }

func main() {
	ch := make(chan string)
	// sending goroutine
	go func ()  {
		ch <- "Hello from sender"
	}()

	// receiving from goroutine
	msg := <-ch
	fmt.Println(msg)
}
