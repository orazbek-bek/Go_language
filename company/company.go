// Package company stores different kinds of employees behind one interface (Exercise 3).
package company

import (
	"fmt"
	"sort"
)

// Employee is implemented by every kind of employee (C1).
type Employee interface {
	GetDetails() string
}

// FullTimeEmployee is paid a fixed monthly salary (C2).
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

// PartTimeEmployee is paid per hour (C2).
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

// GetDetails describes a full-time employee.
func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		f.ID, f.Name, f.MonthlySalary)
}

// GetDetails describes a part-time employee, including the earned pay.
func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Rate: %.2f/h | Hours: %.1f | Pay: %.2f",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked, p.HourlyRate*p.HoursWorked)
}

// Company keeps employees in a map keyed by ID (C3).
type Company struct {
	employees map[uint64]Employee
}

// NewCompany creates a company with an initialized map (C3).
func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

// AddEmployee adds an employee. It fails if the ID already exists (C4).
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

// ListEmployees prints the details of every employee, sorted by ID (C5).
// GetDetails is called through the interface, so each type prints its own details.
func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

// Run adds sample employees, shows a duplicate-ID error and lists everyone.
func Run() {
	c := NewCompany()

	fmt.Println()
	fmt.Println("=== Company ===")

	newEmployees := []Employee{
		FullTimeEmployee{ID: 1, Name: "Aigerim", MonthlySalary: 450000},
		PartTimeEmployee{ID: 2, Name: "Daniyar", HourlyRate: 3000, HoursWorked: 60},
		FullTimeEmployee{ID: 3, Name: "Madina", MonthlySalary: 520000},
	}
	for i, e := range newEmployees {
		id := uint64(i + 1)
		if err := c.AddEmployee(id, e); err != nil {
			fmt.Println("Error:", err)
		}
	}

	// Adding a second employee with ID 2 must be refused.
	err := c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Arman", HourlyRate: 2500, HoursWorked: 20})
	if err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
