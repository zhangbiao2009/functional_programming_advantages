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

func main() {
	emps := []Employee{
		{Name: "Alice Smith", Department: "Engineering", Salary: 150000, Active: true, StartYear: 2018},
		{Name: "Bob Jones", Department: "Sales", Salary: 200000, Active: true, StartYear: 2015},
		{Name: "Carol Wu", Department: "Engineering", Salary: 90000, Active: true, StartYear: 2017},
		{Name: "Dan Lee", Department: "Engineering", Salary: 180000, Active: false, StartYear: 2016},
		{Name: "Eve Park", Department: "Engineering", Salary: 130000, Active: true, StartYear: 2022},
		{Name: "Frank Yi", Department: "Engineering", Salary: 140000, Active: true, StartYear: 2019},
	}
	fmt.Println(SeniorEngineerEmails(emps)) // [alice.smith@company.com frank.yi@company.com]
}
