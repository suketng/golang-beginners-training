//Accept exactly 10 numbers from console and print the sum, average, min and max of them.
//Do not use any collections like arrays, slices and etc.,

package main

import "fmt"

func main() {
	fmt.Println("Please enter ten numbers : ")
	var num, sum, min, max int

	for i := 0; i < 10; i++ {
		fmt.Printf("Enter the number %d: ", i+1)
		fmt.Scan(&num)
		sum += num
		if i == 0 {
			min = num
			max = num
		} else {
			if num < min {
				min = num
			}
			if num > max {
				max = num
			}
		}
	}

	fmt.Println("The Sum of these numbers is : ", sum)
	fmt.Println("The Average of these numbers is : ", sum/10)
	fmt.Println("The Minimum of these numbers is : ", min)
	fmt.Println("The Maximum of these numbers is : ", max)

}
