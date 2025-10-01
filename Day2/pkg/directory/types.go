package directory

type Employee struct {
	ID    int
	Name  string
	Phone string
}

type EmployeeDirectory map[int]Employee
