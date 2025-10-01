package main

import "fmt"

func divide(a, b int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	fmt.Println("Result:", a/b)
}

func main() {
	divide(10, 2) // works
	divide(10, 0) // would panic, but recovered
	fmt.Println("Program continues...")
}
