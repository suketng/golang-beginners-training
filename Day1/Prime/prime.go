package main

import "fmt"

func isPrime(num int) bool {

	fmt.Println("In isPrime 1")
	if num <= 1 {
		return false
	}

	fmt.Println("In isPrime 2")
	for i := 2; i < num; i++ {
		if num%i == 0 {
			return false
		}
	}

	fmt.Println("In isPrime ")
	return true

}

func main() {
	var num int
	fmt.Println("Please enter a number: ")
	fmt.Scan(&num)

	if isPrime(num) {
		fmt.Println("The number is prime")
	} else {
		fmt.Println("The number is not prime")
	}
}
