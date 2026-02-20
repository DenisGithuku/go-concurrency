package main

import (
	"fmt"
	"sync"
)

func square(n int) int {
	return n * n
}

func simulate() {
	numbers := []int{1, 2, 3, 4, 5}
	results := make(chan int, 10)

	var wg sync.WaitGroup

	// fan out
	for _, num := range numbers {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			results <- square(n)
		}(num)
	}

	// fan in
	go func() {
		wg.Wait()
		close(results)
	}()

	var total int
	for r := range results {
		total += r
	}
	fmt.Println("Sum of squares:", total)
}
