package main

import (
	"fmt"
	"os"
)
//TODO
// fix unsigned ints
// add more games
// set up testing properly with go
// add more error checks
// change inputs to accept X
// split up funcs
// use fatalf
// handle decims

func getInput(prompt string) (int, bool) {
	var input int
	fmt.Print(prompt)
	_, err := fmt.Scanf("%d\n", &input)

	if err != nil {
		fmt.Printf("\n[Error] Invalid choice: %v. Please enter an integer\n", err)
		return 0, false
	}
	return input, true

}

func memo_fib(n int, memo map[int]int) int {

	if val, correct := memo[n]; correct {
		return val
	}

	if n == 0 || n == 1 {
		return n
	}

	memo[n] = memo_fib(n-1, memo) + memo_fib(n-2, memo)
	return memo[n]

}

func play_fib() {
	mem := make(map[int]int)
	fmt.Print("\nEnter a number, get a fib \n ")


	// 
	for {
		var fibSequence []int
		var input int
		var valid bool

		fmt.Print("\n----------------------------------")
		input, valid = getInput("\nEnter a fibonacci index or 0 to exit:\n ")
		if valid {
			if input < 0 {
				fmt.Println("Enter a *positive* fibonacci index...")
				continue
			} else if input == 0 {
				break
			}

			//abstract to a diff function to be reusable in other "games"
			for i := 0; i <= int(input); i++ {
				fibSequence = append(fibSequence, memo_fib(i, mem))
			}
			fmt.Println("The first", input, "Fibonacci numbers are", fibSequence)
		}
	}
}

func main_menu() {
	for {
		fmt.Println("----------------------------------")
		fmt.Println("-------- The Number Gamez ---------")
		fmt.Println("----------------------------------")
		fmt.Println("1 - Fibonacci")
		fmt.Println("2 - Buy the DLC")
		fmt.Println("0 - Exit")

		choice, valid := getInput("Pick a game: \n")

		if !valid {
			continue
		}

		switch choice {
		case 0:
			fmt.Println("Byyyyyeeee")
			os.Exit(0)
		case 1:
			play_fib()
		case 2:
			fmt.Println("Oopsie woopsie - nothing here. \nGame coming in a future DLC... Check Steam")
			continue

		default:
			fmt.Println("Bad choice, try again... ")
		}
	}
}

func main() {

	main_menu()

}
