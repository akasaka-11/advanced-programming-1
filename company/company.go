package company

import (
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[%d] %s, full-time, monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[%d] %s, part-time, hourly rate: %.2f, hours worked: %.1f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}

func RunDemo() {
	fmt.Println("\n=== Company ===")
	staff := []struct {
		id       uint64
		employee Employee
	}{
		{1, FullTimeEmployee{ID: 1, Name: "Aliya", MonthlySalary: 450000}},
		{2, PartTimeEmployee{ID: 2, Name: "Aldiyar", HourlyRate: 2500, HoursWorked: 60}},
		{2, FullTimeEmployee{ID: 2, Name: "Zhanar", MonthlySalary: 500000}},
	}

	c := NewCompany()
	for _, s := range staff {
		if err := c.AddEmployee(s.id, s.employee); err != nil {
			fmt.Println("Error:", err)
		}
	}
	c.ListEmployees()
}
