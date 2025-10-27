package main

import (
	"fmt"
	"os"
)

func fib(n int) int {
	if n == 0 || n == 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func main() {
	var input int
	var fibSequence []int

	fmt.Print("Enter a number, get a fib - ")
	_, err := fmt.Scanf("%d\n", &input)
	
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	
	for i := 0; i <= input; i++ {
		fibSequence = append(fibSequence, fib(i))
	}
	fmt.Println("The first", input, "Fibonacci numbers are", fibSequence)

}
