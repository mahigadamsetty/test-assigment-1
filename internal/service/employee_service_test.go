package service
import ("testing"; "test-assignment/internal/model")
type mockEmployeeRepository struct { createFn func(emp *model.Employee) error }
func (m *mockEmployeeRepository) Create(emp *model.Employee) error {
	if m.createFn != nil { return m.createFn(emp) }
	emp.ID = 1; return nil
}
func TestEmployeeService_CreateEmployee_EmptyFirstName(t *testing.T) {
	service := NewEmployeeService(&mockEmployeeRepository{})
	if err := service.CreateEmployee(model.Employee{FirstName: "", LastName: "K", JobTitle: "Dev", Country: "USA", Salary: 70000}); err == nil {
		t.Error("expected error for empty first name")
	}
}
func TestEmployeeService_CreateEmployee_NegativeSalary(t *testing.T) {
	service := NewEmployeeService(&mockEmployeeRepository{})
	if err := service.CreateEmployee(model.Employee{FirstName: "M", LastName: "K", JobTitle: "Dev", Country: "USA", Salary: -5000}); err == nil {
		t.Error("expected error for negative salary")
	}
}
