package main

import (
	"fmt"
	"strings"
)

type Employee struct {
	Name       string
	Department string
	Salary     float64
	Active     bool
	StartYear  int
}

// --- The problem ---
//
// SeniorEngineerEmails finds the email addresses of all *active* engineers
// who started before 2020 and earn more than $100k. The current
// implementation is a 4-level nested for/if/append loop. It works, but:
//
//   - The filter rules are buried inside the loop body
//   - Reusing the "is senior engineer?" predicate elsewhere requires copy-paste
//   - Adding a new rule means editing nested code
//   - You cannot easily reorder or compose the steps
//
// EXERCISE:
//   Refactor into a clean filter -> map style. The bonus tests document
//   the target predicates and transformations as named functions.

func SeniorEngineerEmails(emps []Employee) []string {
	var result []string
	for _, e := range emps {
		if e.Active {
			if e.Department == "Engineering" {
				if e.StartYear < 2020 {
					if e.Salary > 100000 {
						email := strings.ToLower(e.Name) + "@company.com"
						email = strings.ReplaceAll(email, " ", ".")
						result = append(result, email)
					}
				}
			}
		}
	}
	return result
}

func Filter[T any](xs []T, pred func(T) bool) []T {
	var result []T
	for _, x := range xs {
		if pred(x) {
			result = append(result, x)
		}
	}
	return result
}

func Map[T, U any](xs []T, f func(T) U) []U {
	var result []U
	for _, x := range xs {
		result = append(result, f(x))
	}
	return result
}

func FilterEmployees(emps []Employee, pred func(Employee) bool) []Employee {
	var result []Employee
	for _, e := range emps {
		if pred(e) {
			result = append(result, e)
		}
	}
	return result
}

func MapToStrings(emps []Employee, f func(Employee) string) []string {
	var result []string
	for _, e := range emps {
		result = append(result, f(e))
	}
	return result
}

func IsActive(e Employee) bool {
	return e.Active
}
func InDept(name string) func(Employee) bool {
	return func(e Employee) bool {
		return e.Department == name
	}
}

func StartedBefore(year int) func(Employee) bool {
	return func(e Employee) bool {
		return e.StartYear < year
	}
}
func EarnsAtLeast(amount float64) func(Employee) bool {
	return func(e Employee) bool {
		return e.Salary > amount
	}
}

func ToEmail(e Employee) string {
	email := strings.ToLower(e.Name) + "@company.com"
	email = strings.ReplaceAll(email, " ", ".")
	return email
}

func main() {
	emps := []Employee{
		{Name: "Alice Smith", Department: "Engineering", Salary: 150000, Active: true, StartYear: 2018},
		{Name: "Bob Jones", Department: "Sales", Salary: 200000, Active: true, StartYear: 2015},
		{Name: "Carol Wu", Department: "Engineering", Salary: 90000, Active: true, StartYear: 2017},
		{Name: "Dan Lee", Department: "Engineering", Salary: 180000, Active: false, StartYear: 2016},
		{Name: "Eve Park", Department: "Engineering", Salary: 130000, Active: true, StartYear: 2022},
		{Name: "Frank Yi", Department: "Engineering", Salary: 140000, Active: true, StartYear: 2019},
	}
	activeEngineers := Filter(Filter(emps, IsActive), InDept("Engineering"))
	activeEngineers = Filter(activeEngineers, StartedBefore(2020))
	activeEngineers = Filter(activeEngineers, EarnsAtLeast(100000))
	emails := Map(activeEngineers, ToEmail)
	fmt.Println(emails) // [alice.smith@company.com frank.yi@company.com]
}
