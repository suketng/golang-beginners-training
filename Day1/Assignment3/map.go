package main

import (
	"fmt"
)

type Employee struct {
	ID    int
	Name  string
	Phone string
}

// AddEmployee: returns a new map with the added employee
func AddEmployee(employees map[int]Employee, e Employee) map[int]Employee {
	newMap := map[int]Employee{}
	for k, v := range employees {
		newMap[k] = v
	}
	newMap[e.ID] = e
	return newMap
}

// FindEmployee: returns the employee pointer or nil
func FindEmployee(employees map[int]Employee, id int) *Employee {
	if e, ok := employees[id]; ok {
		return &e
	}
	return nil
}

// RemoveEmployee: returns a new map without the given ID
func RemoveEmployee(employees map[int]Employee, id int) map[int]Employee {
	newMap := make(map[int]Employee)
	for k, v := range employees {
		if k != id {
			newMap[k] = v
		}
	}
	return newMap
}

// UpdatePhone: returns a new map with updated phone
func UpdatePhone(employees map[int]Employee, id int, newPhone string) map[int]Employee {
	newMap := make(map[int]Employee)
	for k, v := range employees {
		if k == id {
			updated := Employee{ID: v.ID, Name: v.Name, Phone: newPhone}
			newMap[k] = updated
		} else {
			newMap[k] = v
		}
	}
	return newMap
}

// PrintEmployees: prints all employees
func PrintEmployees(employees map[int]Employee) {
	for _, e := range employees {
		fmt.Printf("ID=%d, Name=%s, Phone=%s\n", e.ID, e.Name, e.Phone)
	}
}

// SearchEmployees: takes a predicate function (lambda-like)
func SearchEmployees(employees map[int]Employee, predicate func(Employee) bool) []Employee {
	results := []Employee{}
	for _, e := range employees {
		if predicate(e) {
			results = append(results, e)
		}
	}
	return results
}

func main1() {
	employees := make(map[int]Employee)

	// Add employees
	employees = AddEmployee(employees, Employee{ID: 1, Name: "Alice", Phone: "111"})
	employees = AddEmployee(employees, Employee{ID: 2, Name: "Bob", Phone: "222"})
	employees = AddEmployee(employees, Employee{ID: 3, Name: "Charlie", Phone: "333"})
	employees = AddEmployee(employees, Employee{ID: 4, Name: "Albert", Phone: "444"})

	fmt.Println("Initial List:")
	PrintEmployees(employees)

	// Update Bob’s phone
	employees = UpdatePhone(employees, 2, "999")

	// Remove Alice
	employees = RemoveEmployee(employees, 1)

	fmt.Println("\nAfter Update & Remove:")
	PrintEmployees(employees)

	// Search employees with name starting with A
	results := SearchEmployees(employees, func(e Employee) bool {
		return e.Name[0] == 'A'
	})
	fmt.Println("\nEmployees whose names start with 'A':")
	for _, e := range results {
		fmt.Printf("%+v\n", e)
	}

	// Search employees with ID > 2
	results = SearchEmployees(employees, func(e Employee) bool {
		return e.ID > 2
	})
	fmt.Println("\nEmployees with ID > 2:")
	for _, e := range results {
		fmt.Printf("%+v\n", e)
	}
}
