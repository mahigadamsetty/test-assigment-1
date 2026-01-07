package service

import (
	"database/sql"
	"testing"

	"test-assignment/internal/model"
)

type mockEmployeeRepository struct {
	createFn                     func(emp *model.Employee) error
	getByIDFn                    func(id int) (*model.Employee, error)
	getAllFn                     func() ([]model.Employee, error)
	updateFn                     func(emp *model.Employee) error
	deleteFn                     func(id int) error
	getSalaryStatsByCountryFn    func(country string) (*model.SalaryStats, error)
	getAverageSalaryByJobTitleFn func(jobTitle string) (float64, error)
}

func (m *mockEmployeeRepository) Create(emp *model.Employee) error {
	if m.createFn != nil {
		return m.createFn(emp)
	}
	emp.ID = 1
	return nil
}

func (m *mockEmployeeRepository) GetByID(id int) (*model.Employee, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(id)
	}
	return &model.Employee{ID: id, FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}, nil
}

func (m *mockEmployeeRepository) GetAll() ([]model.Employee, error) {
	if m.getAllFn != nil {
		return m.getAllFn()
	}
	return []model.Employee{}, nil
}

func (m *mockEmployeeRepository) Update(emp *model.Employee) error {
	if m.updateFn != nil {
		return m.updateFn(emp)
	}
	return nil
}

func (m *mockEmployeeRepository) Delete(id int) error {
	if m.deleteFn != nil {
		return m.deleteFn(id)
	}
	return nil
}

func (m *mockEmployeeRepository) GetSalaryStatsByCountry(country string) (*model.SalaryStats, error) {
	if m.getSalaryStatsByCountryFn != nil {
		return m.getSalaryStatsByCountryFn(country)
	}
	return &model.SalaryStats{Country: country, MinSalary: 50000, MaxSalary: 90000, AverageSalary: 70000}, nil
}

func (m *mockEmployeeRepository) GetAverageSalaryByJobTitle(jobTitle string) (float64, error) {
	if m.getAverageSalaryByJobTitleFn != nil {
		return m.getAverageSalaryByJobTitleFn(jobTitle)
	}
	return 70000.0, nil
}

func TestEmployeeService_CreateEmployee_Validation(t *testing.T) {
	mockRepo := &mockEmployeeRepository{}
	service := NewEmployeeService(mockRepo)

	tests := []struct {
		name     string
		employee model.Employee
		wantErr  bool
	}{
		{
			name: "empty first name",
			employee: model.Employee{
				FirstName: "",
				LastName:  "Kumar",
				JobTitle:  "Developer",
				Country:   "USA",
				Salary:    70000,
			},
			wantErr: true,
		},
		{
			name: "empty last name",
			employee: model.Employee{
				FirstName: "Mahi",
				LastName:  "",
				JobTitle:  "Developer",
				Country:   "USA",
				Salary:    70000,
			},
			wantErr: true,
		},
		{
			name: "empty job title",
			employee: model.Employee{
				FirstName: "Mahi",
				LastName:  "Kumar",
				JobTitle:  "",
				Country:   "USA",
				Salary:    70000,
			},
			wantErr: true,
		},
		{
			name: "empty country",
			employee: model.Employee{
				FirstName: "Mahi",
				LastName:  "Kumar",
				JobTitle:  "Developer",
				Country:   "",
				Salary:    70000,
			},
			wantErr: true,
		},
		{
			name: "salary is zero",
			employee: model.Employee{
				FirstName: "Mahi",
				LastName:  "Kumar",
				JobTitle:  "Developer",
				Country:   "USA",
				Salary:    0,
			},
			wantErr: true,
		},
		{
			name: "salary is negative",
			employee: model.Employee{
				FirstName: "Mahi",
				LastName:  "Kumar",
				JobTitle:  "Developer",
				Country:   "USA",
				Salary:    -5000,
			},
			wantErr: true,
		},
		{
			name: "valid employee",
			employee: model.Employee{
				FirstName: "Mahi",
				LastName:  "Kumar",
				JobTitle:  "Developer",
				Country:   "USA",
				Salary:    70000,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.CreateEmployee(tt.employee)
			if tt.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

func TestEmployeeService_GetEmployeeByID(t *testing.T) {
	tests := []struct {
		name      string
		id        int
		mockRepo  *mockEmployeeRepository
		wantErr   bool
		checkFunc func(t *testing.T, emp *model.Employee)
	}{
		{
			name: "valid id",
			id:   1,
			mockRepo: &mockEmployeeRepository{
				getByIDFn: func(id int) (*model.Employee, error) {
					return &model.Employee{ID: 1, FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}, nil
				},
			},
			wantErr: false,
			checkFunc: func(t *testing.T, emp *model.Employee) {
				if emp.ID != 1 {
					t.Errorf("expected ID 1, got %d", emp.ID)
				}
			},
		},
		{
			name:     "invalid id",
			id:       -1,
			mockRepo: &mockEmployeeRepository{},
			wantErr:  true,
		},
		{
			name: "employee not found",
			id:   999,
			mockRepo: &mockEmployeeRepository{
				getByIDFn: func(id int) (*model.Employee, error) {
					return nil, nil
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEmployeeService(tt.mockRepo)
			emp, err := service.GetEmployeeByID(tt.id)
			if tt.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if !tt.wantErr && tt.checkFunc != nil {
				tt.checkFunc(t, emp)
			}
		})
	}
}

func TestEmployeeService_GetAllEmployees(t *testing.T) {
	mockRepo := &mockEmployeeRepository{
		getAllFn: func() ([]model.Employee, error) {
			return []model.Employee{
				{ID: 1, FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000},
				{ID: 2, FirstName: "John", LastName: "Doe", JobTitle: "Manager", Country: "UK", Salary: 90000},
			}, nil
		},
	}

	service := NewEmployeeService(mockRepo)
	employees, err := service.GetAllEmployees()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(employees) != 2 {
		t.Errorf("expected 2 employees, got %d", len(employees))
	}
}

func TestEmployeeService_UpdateEmployee(t *testing.T) {
	tests := []struct {
		name     string
		employee model.Employee
		mockRepo *mockEmployeeRepository
		wantErr  bool
	}{
		{
			name: "valid update",
			employee: model.Employee{
				ID:        1,
				FirstName: "Mahi",
				LastName:  "Kumar",
				JobTitle:  "Senior Developer",
				Country:   "USA",
				Salary:    90000,
			},
			mockRepo: &mockEmployeeRepository{},
			wantErr:  false,
		},
		{
			name: "invalid id",
			employee: model.Employee{
				ID:        -1,
				FirstName: "Mahi",
				LastName:  "Kumar",
				JobTitle:  "Developer",
				Country:   "USA",
				Salary:    70000,
			},
			mockRepo: &mockEmployeeRepository{},
			wantErr:  true,
		},
		{
			name: "invalid data",
			employee: model.Employee{
				ID:        1,
				FirstName: "",
				LastName:  "Kumar",
				JobTitle:  "Developer",
				Country:   "USA",
				Salary:    70000,
			},
			mockRepo: &mockEmployeeRepository{},
			wantErr:  true,
		},
		{
			name: "employee not found",
			employee: model.Employee{
				ID:        999,
				FirstName: "Mahi",
				LastName:  "Kumar",
				JobTitle:  "Developer",
				Country:   "USA",
				Salary:    70000,
			},
			mockRepo: &mockEmployeeRepository{
				updateFn: func(emp *model.Employee) error {
					return sql.ErrNoRows
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEmployeeService(tt.mockRepo)
			err := service.UpdateEmployee(tt.employee)
			if tt.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

func TestEmployeeService_DeleteEmployee(t *testing.T) {
	tests := []struct {
		name     string
		id       int
		mockRepo *mockEmployeeRepository
		wantErr  bool
	}{
		{
			name:     "valid delete",
			id:       1,
			mockRepo: &mockEmployeeRepository{},
			wantErr:  false,
		},
		{
			name:     "invalid id",
			id:       -1,
			mockRepo: &mockEmployeeRepository{},
			wantErr:  true,
		},
		{
			name: "employee not found",
			id:   999,
			mockRepo: &mockEmployeeRepository{
				deleteFn: func(id int) error {
					return sql.ErrNoRows
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEmployeeService(tt.mockRepo)
			err := service.DeleteEmployee(tt.id)
			if tt.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

func TestEmployeeService_CalculateNetSalary(t *testing.T) {
	tests := []struct {
		name       string
		employeeID int
		mockRepo   *mockEmployeeRepository
		wantErr    bool
		checkFunc  func(t *testing.T, calc *model.SalaryCalculation)
	}{
		{
			name:       "India - 10% TDS",
			employeeID: 1,
			mockRepo: &mockEmployeeRepository{
				getByIDFn: func(id int) (*model.Employee, error) {
					return &model.Employee{ID: 1, FirstName: "Raj", LastName: "Singh", JobTitle: "Developer", Country: "India", Salary: 100000}, nil
				},
			},
			wantErr: false,
			checkFunc: func(t *testing.T, calc *model.SalaryCalculation) {
				if calc.TDSRate != 10.0 {
					t.Errorf("expected TDS rate 10%%, got %.2f%%", calc.TDSRate)
				}
				if calc.TDSAmount != 10000.0 {
					t.Errorf("expected TDS amount 10000, got %.2f", calc.TDSAmount)
				}
				if calc.NetSalary != 90000.0 {
					t.Errorf("expected net salary 90000, got %.2f", calc.NetSalary)
				}
			},
		},
		{
			name:       "USA - 12% TDS",
			employeeID: 1,
			mockRepo: &mockEmployeeRepository{
				getByIDFn: func(id int) (*model.Employee, error) {
					return &model.Employee{ID: 1, FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 100000}, nil
				},
			},
			wantErr: false,
			checkFunc: func(t *testing.T, calc *model.SalaryCalculation) {
				if calc.TDSRate != 12.0 {
					t.Errorf("expected TDS rate 12%%, got %.2f%%", calc.TDSRate)
				}
				if calc.TDSAmount != 12000.0 {
					t.Errorf("expected TDS amount 12000, got %.2f", calc.TDSAmount)
				}
				if calc.NetSalary != 88000.0 {
					t.Errorf("expected net salary 88000, got %.2f", calc.NetSalary)
				}
			},
		},
		{
			name:       "Other Country - No TDS",
			employeeID: 1,
			mockRepo: &mockEmployeeRepository{
				getByIDFn: func(id int) (*model.Employee, error) {
					return &model.Employee{ID: 1, FirstName: "Sarah", LastName: "Johnson", JobTitle: "Developer", Country: "Canada", Salary: 100000}, nil
				},
			},
			wantErr: false,
			checkFunc: func(t *testing.T, calc *model.SalaryCalculation) {
				if calc.TDSRate != 0.0 {
					t.Errorf("expected TDS rate 0%%, got %.2f%%", calc.TDSRate)
				}
				if calc.TDSAmount != 0.0 {
					t.Errorf("expected TDS amount 0, got %.2f", calc.TDSAmount)
				}
				if calc.NetSalary != 100000.0 {
					t.Errorf("expected net salary 100000, got %.2f", calc.NetSalary)
				}
			},
		},
		{
			name:       "Invalid employee ID",
			employeeID: -1,
			mockRepo:   &mockEmployeeRepository{},
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEmployeeService(tt.mockRepo)
			calc, err := service.CalculateNetSalary(tt.employeeID)
			if tt.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if !tt.wantErr && tt.checkFunc != nil {
				tt.checkFunc(t, calc)
			}
		})
	}
}

func TestEmployeeService_GetSalaryStatsByCountry(t *testing.T) {
	tests := []struct {
		name     string
		country  string
		mockRepo *mockEmployeeRepository
		wantErr  bool
	}{
		{
			name:    "valid country",
			country: "USA",
			mockRepo: &mockEmployeeRepository{
				getSalaryStatsByCountryFn: func(country string) (*model.SalaryStats, error) {
					return &model.SalaryStats{Country: "USA", MinSalary: 70000, MaxSalary: 90000, AverageSalary: 80000}, nil
				},
			},
			wantErr: false,
		},
		{
			name:     "empty country",
			country:  "",
			mockRepo: &mockEmployeeRepository{},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEmployeeService(tt.mockRepo)
			stats, err := service.GetSalaryStatsByCountry(tt.country)
			if tt.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if !tt.wantErr && stats == nil {
				t.Error("expected stats to be returned")
			}
		})
	}
}

func TestEmployeeService_GetAverageSalaryByJobTitle(t *testing.T) {
	tests := []struct {
		name     string
		jobTitle string
		mockRepo *mockEmployeeRepository
		wantErr  bool
	}{
		{
			name:     "valid job title",
			jobTitle: "Developer",
			mockRepo: &mockEmployeeRepository{
				getAverageSalaryByJobTitleFn: func(jobTitle string) (float64, error) {
					return 75000.0, nil
				},
			},
			wantErr: false,
		},
		{
			name:     "empty job title",
			jobTitle: "",
			mockRepo: &mockEmployeeRepository{},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewEmployeeService(tt.mockRepo)
			avgSalary, err := service.GetAverageSalaryByJobTitle(tt.jobTitle)
			if tt.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if !tt.wantErr && avgSalary <= 0 {
				t.Error("expected positive average salary")
			}
		})
	}
}
