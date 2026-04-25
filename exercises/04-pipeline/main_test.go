package main

import (
	"reflect"
	"testing"
)

func sampleEmployees() []Employee {
	return []Employee{
		{Name: "Alice Smith", Department: "Engineering", Salary: 150000, Active: true, StartYear: 2018},
		{Name: "Bob Jones", Department: "Sales", Salary: 200000, Active: true, StartYear: 2015},
		{Name: "Carol Wu", Department: "Engineering", Salary: 90000, Active: true, StartYear: 2017},
		{Name: "Dan Lee", Department: "Engineering", Salary: 180000, Active: false, StartYear: 2016},
		{Name: "Eve Park", Department: "Engineering", Salary: 130000, Active: true, StartYear: 2022},
		{Name: "Frank Yi", Department: "Engineering", Salary: 140000, Active: true, StartYear: 2019},
	}
}

func TestSeniorEngineerEmails(t *testing.T) {
	got := SeniorEngineerEmails(sampleEmployees())
	want := []string{"alice.smith@company.com", "frank.yi@company.com"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
