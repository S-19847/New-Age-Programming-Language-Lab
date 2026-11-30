
package main

import (
	"fmt"
	"time"
)

func square(ch chan int) {
	fmt.Println("Goroutine 1 started: Computing Squares")
	time.Sleep(1 * time.Second)

	result := 5 * 5
	fmt.Println("Goroutine 1 completed: Square of 5 =", result)

	ch <- result
}

func fibonacci(ch chan int) {
	fmt.Println("Goroutine 3 started: Computing Fibonacci")
	time.Sleep(2 * time.Second)

	a, b := 0, 1
	for i := 0; i < 7; i++ {
		a, b = b, a+b
	}

	fmt.Println("Goroutine 3 completed: Fibonacci of 7 =", a)
	ch <- a
}

func cube(ch chan int) {
	fmt.Println("Goroutine 2 started: Computing Cubes")
	time.Sleep(3 * time.Second)

	result := 5 * 5 * 5
	fmt.Println("Goroutine 2 completed: Cube of 5 =", result)

	ch <- result
}

func main() {
	fmt.Println("--- Concurrent Tasks Using Goroutines and Channels ---")
	fmt.Println()

	squareCh := make(chan int)
	cubeCh := make(chan int)
	fibonacciCh := make(chan int)

	go square(squareCh)
	go cube(cubeCh)
	go fibonacci(fibonacciCh)

	squareResult := <-squareCh
	cubeResult := <-cubeCh
	fibonacciResult := <-fibonacciCh

	fmt.Println()
	fmt.Println("Results collected through channel:")
	fmt.Println("Square Result     :", squareResult)
	fmt.Println("Cube Result       :", cubeResult)
	fmt.Println("Fibonacci Result  :", fibonacciResult)

	fmt.Println()
	fmt.Println("All goroutines completed successfully.")
}
