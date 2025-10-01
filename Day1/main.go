package main

import (
	"fmt"
)

// Function to check if a number is prime
func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}

	return true
}

// Function to check if a number is odd, even or prime
func checkNumber(num int) {
	if num%2 == 0 {
		fmt.Printf("%d is Even\n", num)
	} else {
		fmt.Printf("%d is Odd\n", num)
	}

	switch isPrime(num) {
	case true:
		fmt.Println(num, "is also a Prime number")
	case false:
		fmt.Println(num, "is not a Prime number")
	}
}

// Function to print square and cube of a number
func printSquareAndCube(num int) {
	square := num * num
	cube := num * num * num
	fmt.Println("Square of", num, "is", square)
	fmt.Printf("Cube of %d is %d\n", num, cube)
}

// Function to calculate Simple Interest
func calculateSimpleInterest(P float64, T float64, R float64) {
	const denominator = 100.0
	SI := (P * T * R) / denominator
	fmt.Printf("Simple Interest for P=Rs. %.2f, T=%.2f years, R=%.2f%% is Rs. %.2f\n",
		P, T, R, SI)
}

// Function to process numbers
func processNumbers() {
	var num float64
	var sum float64 = 0
	var count int = 10
	var min, max float64
	firstInput := true

	fmt.Println("Enter 10 numbers:")

	for i := 1; i <= count; i++ {
		fmt.Printf("Enter number %d: ", i)
		fmt.Scan(&num)

		sum += num

		if firstInput {
			min, max = num, num
			firstInput = false
		} else {
			if num < min {
				min = num
			}
			if num > max {
				max = num
			}
		}
	}

	avg := calculateAverage(sum, count)

	fmt.Println("\nResults")
	fmt.Printf("Total numbers entered: %d\n", count)
	fmt.Printf("Sum: %.2f\n", sum)
	fmt.Printf("Average: %.2f\n", avg)
	fmt.Printf("Smallest number: %.2f\n", min)
	fmt.Printf("Largest number: %.2f\n", max)

}

func calculateAverage(sum float64, count int) float64 {
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func main() {
	// 1. Odd / Even / Prime
	var num int
	fmt.Print("Enter a number: ")
	fmt.Scan(&num)
	checkNumber(num)

	// 2. Square and cube
	fmt.Println("Enter another number to find its square and cube:")
	fmt.Scanln(&num)
	printSquareAndCube(num)

	// 3. Simple Interest
	var P, T, R float64
	fmt.Print("Enter Principal, Time(in years), and Rate of Interest (separated by space): ")
	fmt.Scanf("%f %f %f", &P, &T, &R)
	calculateSimpleInterest(P, T, R)

	// 4. Process Numbers
	processNumbers()
}
