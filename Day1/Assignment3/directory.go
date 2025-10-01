package main

import (
	"fmt"
)

type Employee struct {
	ID    int
	Name  string
	Phone string
}

type EmployeeNotFoundError struct {
	ID int
}

type NoEmployeesMatchedError struct {
	Condition string
}

func (enfe EmployeeNotFoundError) Error() string {
	return fmt.Sprintf("employee with ID %d not found", enfe.ID)
}

func (neme NoEmployeesMatchedError) Error() string {
	return fmt.Sprintf("no employees matched condition: %s", neme.Condition)
}

// Add a new employee (always succeeds)
func AddEmployee(list []Employee, e Employee) []Employee {
	return append(list, e)
}

// Find employee by ID
func FindEmployee(list []Employee, id int) (*Employee, error) {
	for _, e := range list {
		if e.ID == id {
			return &e, nil
		}
	}
	return nil, EmployeeNotFoundError{ID: id}
}

// Remove employee by ID
func RemoveEmployee(list []Employee, id int) ([]Employee, error) {
	newList := []Employee{}
	found := false
	for _, e := range list {
		if e.ID != id {
			newList = append(newList, e)
		} else {
			found = true
		}
	}
	if !found {
		return list, EmployeeNotFoundError{ID: id}
	}
	return newList, nil
}

// Update employee phone
func UpdatePhone(list []Employee, id int, newPhone string) ([]Employee, error) {
	newList := []Employee{}
	updated := false
	for _, e := range list {
		if e.ID == id {
			updatedEmp := Employee{ID: e.ID, Name: e.Name, Phone: newPhone}
			newList = append(newList, updatedEmp)
			updated = true
		} else {
			newList = append(newList, e)
		}
	}
	if !updated {
		return list, EmployeeNotFoundError{ID: id}
	}
	return newList, nil
}

// Print all employees
func PrintEmployees(list []Employee) {
	for _, e := range list {
		fmt.Printf("ID=%d, Name=%s, Phone=%s\n", e.ID, e.Name, e.Phone)
	}
}

// Search employees using predicate
func SearchEmployees(list []Employee, predicate func(Employee) bool, desc string) ([]Employee, error) {
	results := []Employee{}
	for _, e := range list {
		if predicate(e) {
			results = append(results, e)
		}
	}
	if len(results) == 0 {
		return nil, NoEmployeesMatchedError{Condition: desc}
	}
	return results, nil
}

// ----------------- Main Demo -----------------
func main() {
	var employees []Employee

	// Add employees
	employees = AddEmployee(employees, Employee{ID: 1, Name: "Krishna", Phone: "111"})
	employees = AddEmployee(employees, Employee{ID: 2, Name: "Mohan", Phone: "222"})
	employees = AddEmployee(employees, Employee{ID: 3, Name: "Koyya", Phone: "333"})

	fmt.Println("Initial List:")
	PrintEmployees(employees)

	// Find employee
	emp, err := FindEmployee(employees, 5)
	if err != nil {
		switch err.(type) {
		case EmployeeNotFoundError:
			fmt.Println("\nFind Error:", err)
		default:
			fmt.Println("\nUnknown Error:", err)
		}
	} else {
		fmt.Printf("\nFound: %+v\n", *emp)
	}

	// Search employees (names start with K)
	if results, err := SearchEmployees(employees, func(e Employee) bool {
		return e.Name[0] == 'K'
	}, "Name starts with K"); err != nil {
		switch err.(type) {
		case NoEmployeesMatchedError:
			fmt.Println("\nSearch Error:", err)
		}
	} else {
		fmt.Println("\nEmployees whose names start with 'K':")
		PrintEmployees(results)
	}

	// Update phone
	if updated, err := UpdatePhone(employees, 2, "999"); err != nil {
		fmt.Println("\nUpdate Error:", err)
	} else {
		employees = updated
		fmt.Println("\nEmployees after update:")
		PrintEmployees(employees)
	}

	// Remove employee
	if updated, err := RemoveEmployee(employees, 10); err != nil {
		fmt.Println("\nRemove Error:", err)
	} else {
		employees = updated
		fmt.Println("\nEmployees after removal:")
		PrintEmployees(employees)
	}
}
