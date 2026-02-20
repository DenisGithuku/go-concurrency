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
	go func() {
		ch <- "Hello from sender"
	}()

	// receiving from goroutine
	msg := <-ch
	fmt.Println(msg)

	// select
	ch1 := make(chan int)
	ch2 := make(chan string)
	go func ()  {
		ch1 <- 2
	}()
	select {
	case msg1 := <-ch1:
		fmt.Println("Received:", msg1)
	case ch2 <- "Hello":
		fmt.Println("Sent a message on ch2")
	default:
		fmt.Println("No communication")
	}

	// fan-out-in
	simulate()
}
