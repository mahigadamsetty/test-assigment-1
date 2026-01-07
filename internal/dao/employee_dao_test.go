package dao

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"

	"test-assignment/internal/model"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}

	schema := `
	CREATE TABLE employees (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		first_name TEXT NOT NULL,
		last_name TEXT NOT NULL,
		job_title TEXT NOT NULL,
		country TEXT NOT NULL DEFAULT '',
		salary INTEGER NOT NULL
	);`

	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	return db
}

func TestEmployeeRepository_Create_Success(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEmployeeRepository(db)

	emp := &model.Employee{
		FirstName: "Mahi",
		LastName:  "Kumar",
		JobTitle:  "Developer",
		Country:   "USA",
		Salary:    70000,
	}

	err := repo.Create(emp)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if emp.ID == 0 {
		t.Error("expected employee ID to be set after creation")
	}
}

func TestEmployeeRepository_Create_DBError(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewEmployeeRepository(db)

	emp := &model.Employee{
		FirstName: "Mahi",
		LastName:  "Kumar",
		JobTitle:  "Developer",
		Country:   "USA",
		Salary:    70000,
	}

	err = repo.Create(emp)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestEmployeeRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEmployeeRepository(db)

	// Create an employee first
	emp := &model.Employee{
		FirstName: "Mahi",
		LastName:  "Kumar",
		JobTitle:  "Developer",
		Country:   "USA",
		Salary:    70000,
	}
	repo.Create(emp)

	// Test getting existing employee
	retrieved, err := repo.GetByID(emp.ID)
	if err != nil {
		t.Fatalf("failed to get employee: %v", err)
	}

	if retrieved == nil {
		t.Fatal("expected employee to be found")
	}

	if retrieved.FirstName != emp.FirstName {
		t.Errorf("expected first name %s, got %s", emp.FirstName, retrieved.FirstName)
	}

	if retrieved.Country != emp.Country {
		t.Errorf("expected country %s, got %s", emp.Country, retrieved.Country)
	}

	// Test getting non-existent employee
	notFound, err := repo.GetByID(9999)
	if err != nil {
		t.Fatalf("expected no error for non-existent employee: %v", err)
	}

	if notFound != nil {
		t.Error("expected nil for non-existent employee")
	}
}

func TestEmployeeRepository_GetAll(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEmployeeRepository(db)

	// Initially empty
	employees, err := repo.GetAll()
	if err != nil {
		t.Fatalf("failed to get all employees: %v", err)
	}

	if len(employees) != 0 {
		t.Errorf("expected 0 employees, got %d", len(employees))
	}

	// Create multiple employees
	emp1 := &model.Employee{FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}
	emp2 := &model.Employee{FirstName: "John", LastName: "Doe", JobTitle: "Manager", Country: "UK", Salary: 90000}

	repo.Create(emp1)
	repo.Create(emp2)

	employees, err = repo.GetAll()
	if err != nil {
		t.Fatalf("failed to get all employees: %v", err)
	}

	if len(employees) != 2 {
		t.Errorf("expected 2 employees, got %d", len(employees))
	}
}

func TestEmployeeRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEmployeeRepository(db)

	// Create an employee
	emp := &model.Employee{
		FirstName: "Mahi",
		LastName:  "Kumar",
		JobTitle:  "Developer",
		Country:   "USA",
		Salary:    70000,
	}
	repo.Create(emp)

	// Update the employee
	emp.FirstName = "Mahidhar"
	emp.JobTitle = "Senior Developer"
	emp.Country = "Canada"
	emp.Salary = 90000

	err := repo.Update(emp)
	if err != nil {
		t.Fatalf("failed to update employee: %v", err)
	}

	// Verify the update
	updated, err := repo.GetByID(emp.ID)
	if err != nil {
		t.Fatalf("failed to get updated employee: %v", err)
	}

	if updated.FirstName != "Mahidhar" {
		t.Errorf("expected first name Mahidhar, got %s", updated.FirstName)
	}

	if updated.JobTitle != "Senior Developer" {
		t.Errorf("expected job title Senior Developer, got %s", updated.JobTitle)
	}

	if updated.Country != "Canada" {
		t.Errorf("expected country Canada, got %s", updated.Country)
	}

	if updated.Salary != 90000 {
		t.Errorf("expected salary 90000, got %d", updated.Salary)
	}

	// Test updating non-existent employee
	nonExistent := &model.Employee{ID: 9999, FirstName: "Test", LastName: "User", JobTitle: "Tester", Country: "Test", Salary: 50000}
	err = repo.Update(nonExistent)
	if err != sql.ErrNoRows {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestEmployeeRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEmployeeRepository(db)

	// Create an employee
	emp := &model.Employee{
		FirstName: "Mahi",
		LastName:  "Kumar",
		JobTitle:  "Developer",
		Country:   "USA",
		Salary:    70000,
	}
	repo.Create(emp)

	// Delete the employee
	err := repo.Delete(emp.ID)
	if err != nil {
		t.Fatalf("failed to delete employee: %v", err)
	}

	// Verify deletion
	deleted, err := repo.GetByID(emp.ID)
	if err != nil {
		t.Fatalf("failed to check deleted employee: %v", err)
	}

	if deleted != nil {
		t.Error("expected employee to be deleted")
	}

	// Test deleting non-existent employee
	err = repo.Delete(9999)
	if err != sql.ErrNoRows {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestEmployeeRepository_GetSalaryStatsByCountry(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEmployeeRepository(db)

	// Create employees in different countries
	emp1 := &model.Employee{FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}
	emp2 := &model.Employee{FirstName: "John", LastName: "Doe", JobTitle: "Manager", Country: "USA", Salary: 90000}
	emp3 := &model.Employee{FirstName: "Raj", LastName: "Singh", JobTitle: "Developer", Country: "India", Salary: 50000}
	emp4 := &model.Employee{FirstName: "Sarah", LastName: "Johnson", JobTitle: "Senior Dev", Country: "USA", Salary: 80000}

	repo.Create(emp1)
	repo.Create(emp2)
	repo.Create(emp3)
	repo.Create(emp4)

	// Test getting stats for USA
	stats, err := repo.GetSalaryStatsByCountry("USA")
	if err != nil {
		t.Fatalf("failed to get salary stats: %v", err)
	}

	if stats == nil {
		t.Fatal("expected stats to be returned")
	}

	if stats.Country != "USA" {
		t.Errorf("expected country USA, got %s", stats.Country)
	}

	if stats.MinSalary != 70000 {
		t.Errorf("expected min salary 70000, got %d", stats.MinSalary)
	}

	if stats.MaxSalary != 90000 {
		t.Errorf("expected max salary 90000, got %d", stats.MaxSalary)
	}

	expectedAvg := (70000.0 + 90000.0 + 80000.0) / 3.0
	if stats.AverageSalary != expectedAvg {
		t.Errorf("expected average salary %.2f, got %.2f", expectedAvg, stats.AverageSalary)
	}

	// Test getting stats for country with no employees
	noStats, err := repo.GetSalaryStatsByCountry("Canada")
	if err != nil {
		t.Fatalf("expected no error for non-existent country: %v", err)
	}

	if noStats != nil {
		t.Error("expected nil for country with no employees")
	}
}

func TestEmployeeRepository_GetAverageSalaryByJobTitle(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEmployeeRepository(db)

	// Create employees with different job titles
	emp1 := &model.Employee{FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}
	emp2 := &model.Employee{FirstName: "John", LastName: "Doe", JobTitle: "Manager", Country: "USA", Salary: 90000}
	emp3 := &model.Employee{FirstName: "Raj", LastName: "Singh", JobTitle: "Developer", Country: "India", Salary: 60000}

	repo.Create(emp1)
	repo.Create(emp2)
	repo.Create(emp3)

	// Test getting average for Developer
	avgSalary, err := repo.GetAverageSalaryByJobTitle("Developer")
	if err != nil {
		t.Fatalf("failed to get average salary: %v", err)
	}

	expectedAvg := (70000.0 + 60000.0) / 2.0
	if avgSalary != expectedAvg {
		t.Errorf("expected average salary %.2f, got %.2f", expectedAvg, avgSalary)
	}

	// Test getting average for job title with no employees
	noAvg, err := repo.GetAverageSalaryByJobTitle("CEO")
	if err != nil {
		t.Fatalf("expected no error for non-existent job title: %v", err)
	}

	if noAvg != 0 {
		t.Errorf("expected 0 for job title with no employees, got %.2f", noAvg)
	}
}
