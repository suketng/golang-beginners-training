package directory

import "fmt"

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
