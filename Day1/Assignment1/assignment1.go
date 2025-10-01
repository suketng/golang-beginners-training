//Write a program to calculate the metrics of a shape

package main

import "fmt"

func circleMetrics(radius float64) {
	fmt.Println("The area of circle is : ", 3.14*radius*radius)
	fmt.Println("The perimeter of circle is : ", 2*3.14*radius)
	fmt.Println("The diameter of circle is : ", 2*radius)
}

func rectangleMetrics(length, width float64) {
	fmt.Println("The area of rectangle is : ", length*width)
	fmt.Println("The perimeter of rectangle is : ", 2*(length+width))
}

func triangleMetrics(base, height float64) {
	fmt.Println("The area of triangle is : ", 0.5*base*height)
}

func squareMetrics(length float64) {
	fmt.Println("The area of square is : ", length*length)
	fmt.Println("The perimeter of square is : ", 4*length)
}

func main() {

	var shape int

	for {
		fmt.Printf("\nChoose a shape to calulate metrics \n")
		fmt.Println("1. Circle")
		fmt.Println("2. Rectangle")
		fmt.Println("3. Triangle")
		fmt.Println("4. Square")
		fmt.Println("5. Exit")
		fmt.Scan(&shape)

		switch shape {
		case 1:
			fmt.Println("Enter the radius of the circle")
			var radius float64
			fmt.Scan(&radius)
			circleMetrics(radius)
		case 2:
			var length, width float64
			fmt.Println("Enter the length of the rectangle")
			fmt.Scan(&length)
			fmt.Println("Enter the width of the rectangle")
			fmt.Scan(&width)

			rectangleMetrics(length, width)
		case 3:
			var base, height float64
			fmt.Println("Enter the base of the triangle")
			fmt.Scan(&base)
			fmt.Println("Enter the height of the triangle")
			fmt.Scan(&height)
			triangleMetrics(base, height)
		case 4:
			fmt.Println("Enter the length of the square")
			var length float64
			fmt.Scan(&length)
			squareMetrics(length)
		case 5:
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid choice")
			return
		}
	}
}
