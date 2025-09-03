package main

import (
	"fmt"
)

func main() {
	// Create two unbuffered channels for communication.
	// 'in' is for sending numbers to be multiplied.
	// 'out' is for receiving the results.
	out := make(chan int)
	in := make(chan int)

	// Launch three concurrent goroutines.
	// Each goroutine will wait for a number on the 'in' channel,
	// multiply it by two, and send the result to the 'out' channel.
	go multiplyByTwo(in, out)
	go multiplyByTwo(in, out)
	go multiplyByTwo(in, out)

	// Launch a separate goroutine to send data.
	// This goroutine sends four numbers to the 'in' channel.
	// This unblocks the waiting 'multiplyByTwo' goroutines one by one.
	go func() {
		in <- 1 // Send 1 to 'in'
		in <- 2 // Send 2 to 'in'
		in <- 3 // Send 3 to 'in'
		in <- 4 // Send 4 to 'in'
	}()

	// The main goroutine now waits to receive four results from the 'out' channel.
	// This is a blocking operation, and the main goroutine will pause
	// until a value is available. The order of results is not guaranteed.
	fmt.Println(<-out)
	fmt.Println(<-out)
	fmt.Println(<-out)
	fmt.Println(<-out)
}

// multiplyByTwo is a function that runs as a goroutine.
// It takes a receive-only channel 'in' and a send-only channel 'out'.
func multiplyByTwo(in <-chan int, out chan<- int) {
	fmt.Println("Initializing goroutine...")
	// The `for {}` creates an infinite loop.
	// This goroutine will run forever, constantly waiting for data.
	for {
		// This line is a blocking receive operation.
		// The goroutine waits here until a value is sent to the 'in' channel.
		num := <-in

		// Once a value is received, multiply it by 2.
		result := num * 2

		// This line is a blocking send operation.
		// The goroutine sends the result to the 'out' channel.
		// It waits until the main goroutine is ready to receive it.
		out <- result
	}
}
