package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"test-assignment/internal/model"
	"test-assignment/internal/service"
	"testing"

	"github.com/gin-gonic/gin"
)

// Fake service just to satisfy handler dependency

type mockEmployeeService struct {
	createFn                     func(model.Employee) error
	getByIDFn                    func(int) (*model.Employee, error)
	getAllFn                     func() ([]model.Employee, error)
	updateFn                     func(model.Employee) error
	deleteFn                     func(int) error
	calculateNetSalaryFn         func(int) (*model.SalaryCalculation, error)
	getSalaryStatsByCountryFn    func(string) (*model.SalaryStats, error)
	getAverageSalaryByJobTitleFn func(string) (float64, error)
}

func (m *mockEmployeeService) CreateEmployee(emp model.Employee) error {
	if m.createFn != nil {
		return m.createFn(emp)
	}
	return nil
}

func (m *mockEmployeeService) GetEmployeeByID(id int) (*model.Employee, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(id)
	}
	return &model.Employee{ID: id, FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}, nil
}

func (m *mockEmployeeService) GetAllEmployees() ([]model.Employee, error) {
	if m.getAllFn != nil {
		return m.getAllFn()
	}
	return []model.Employee{}, nil
}

func (m *mockEmployeeService) UpdateEmployee(emp model.Employee) error {
	if m.updateFn != nil {
		return m.updateFn(emp)
	}
	return nil
}

func (m *mockEmployeeService) DeleteEmployee(id int) error {
	if m.deleteFn != nil {
		return m.deleteFn(id)
	}
	return nil
}

func (m *mockEmployeeService) CalculateNetSalary(id int) (*model.SalaryCalculation, error) {
	if m.calculateNetSalaryFn != nil {
		return m.calculateNetSalaryFn(id)
	}
	return &model.SalaryCalculation{EmployeeID: id, GrossSalary: 100000, TDSRate: 10, TDSAmount: 10000, NetSalary: 90000, Country: "India"}, nil
}

func (m *mockEmployeeService) GetSalaryStatsByCountry(country string) (*model.SalaryStats, error) {
	if m.getSalaryStatsByCountryFn != nil {
		return m.getSalaryStatsByCountryFn(country)
	}
	return &model.SalaryStats{Country: country, MinSalary: 50000, MaxSalary: 90000, AverageSalary: 70000}, nil
}

func (m *mockEmployeeService) GetAverageSalaryByJobTitle(jobTitle string) (float64, error) {
	if m.getAverageSalaryByJobTitleFn != nil {
		return m.getAverageSalaryByJobTitleFn(jobTitle)
	}
	return 70000.0, nil
}

func TestEmployeeHandler_CreateEmployee_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		createFn: func(emp model.Employee) error {
			return nil
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	reqBody := `{"firstName":"Mahi","lastName":"Kumar","jobTitle":"Developer","country":"USA", "salary":70000}`
	req := httptest.NewRequest("POST", "/employees", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req

	handler.CreateEmployee(c)
	if rec.Code != 201 {
		t.Errorf("expected status 201, got %d", rec.Code)
	}
}

func TestCreateEmployee_InvalidEmployee_Returns400(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		createFn: func(emp model.Employee) error {
			return service.ErrInvalidEmployee
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	reqBody := []byte(`{
		"first_name": "",
		"last_name": "Kumar",
		"job_title": "Developer",
		"salary": 70000
	}`)

	req := httptest.NewRequest(http.MethodPost, "/employees", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.CreateEmployee(c)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestEmployeeHandler_GetEmployeeByID_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		getByIDFn: func(id int) (*model.Employee, error) {
			return &model.Employee{ID: 1, FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}, nil
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/employees/1", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	handler.GetEmployeeByID(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestEmployeeHandler_GetEmployeeByID_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		getByIDFn: func(id int) (*model.Employee, error) {
			return nil, service.ErrEmployeeNotFound
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/employees/999", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "999"}}

	handler.GetEmployeeByID(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestEmployeeHandler_GetEmployeeByID_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{}
	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/employees/invalid", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "invalid"}}

	handler.GetEmployeeByID(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestEmployeeHandler_GetAllEmployees_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		getAllFn: func() ([]model.Employee, error) {
			return []model.Employee{
				{ID: 1, FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000},
				{ID: 2, FirstName: "John", LastName: "Doe", JobTitle: "Manager", Country: "UK", Salary: 90000},
			}, nil
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/employees", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req

	handler.GetAllEmployees(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestEmployeeHandler_UpdateEmployee_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		updateFn: func(emp model.Employee) error {
			return nil
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	reqBody := `{"firstName":"Mahidhar","lastName":"Kumar","jobTitle":"Senior Developer","country":"Canada","salary":90000}`
	req := httptest.NewRequest("PUT", "/employees/1", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	handler.UpdateEmployee(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestEmployeeHandler_UpdateEmployee_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		updateFn: func(emp model.Employee) error {
			return service.ErrEmployeeNotFound
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	reqBody := `{"firstName":"Mahi","lastName":"Kumar","jobTitle":"Developer","country":"USA","salary":70000}`
	req := httptest.NewRequest("PUT", "/employees/999", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "999"}}

	handler.UpdateEmployee(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestEmployeeHandler_UpdateEmployee_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{}
	handler := NewEmployeeHandler(mockSvc)

	reqBody := `{"firstName":"Mahi","lastName":"Kumar","jobTitle":"Developer","country":"USA","salary":70000}`
	req := httptest.NewRequest("PUT", "/employees/invalid", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "invalid"}}

	handler.UpdateEmployee(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestEmployeeHandler_DeleteEmployee_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		deleteFn: func(id int) error {
			return nil
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/employees/1", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	handler.DeleteEmployee(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestEmployeeHandler_DeleteEmployee_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		deleteFn: func(id int) error {
			return service.ErrEmployeeNotFound
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/employees/999", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "999"}}

	handler.DeleteEmployee(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestEmployeeHandler_DeleteEmployee_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{}
	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("DELETE", "/employees/invalid", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "invalid"}}

	handler.DeleteEmployee(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestEmployeeHandler_CalculateNetSalary_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		calculateNetSalaryFn: func(id int) (*model.SalaryCalculation, error) {
			return &model.SalaryCalculation{
				EmployeeID:  1,
				GrossSalary: 100000,
				TDSRate:     10.0,
				TDSAmount:   10000,
				NetSalary:   90000,
				Country:     "India",
			}, nil
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/employees/1/salary", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	handler.CalculateNetSalary(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestEmployeeHandler_CalculateNetSalary_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		calculateNetSalaryFn: func(id int) (*model.SalaryCalculation, error) {
			return nil, service.ErrEmployeeNotFound
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/employees/999/salary", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "999"}}

	handler.CalculateNetSalary(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestEmployeeHandler_GetSalaryStatsByCountry_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		getSalaryStatsByCountryFn: func(country string) (*model.SalaryStats, error) {
			return &model.SalaryStats{
				Country:       "USA",
				MinSalary:     70000,
				MaxSalary:     90000,
				AverageSalary: 80000,
			}, nil
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/salary-stats?country=USA", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req

	handler.GetSalaryStatsByCountry(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestEmployeeHandler_GetSalaryStatsByCountry_MissingParam(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{}
	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/salary-stats", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req

	handler.GetSalaryStatsByCountry(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestEmployeeHandler_GetAverageSalaryByJobTitle_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{
		getAverageSalaryByJobTitleFn: func(jobTitle string) (float64, error) {
			return 75000.0, nil
		},
	}

	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/salary-average?jobTitle=Developer", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req

	handler.GetAverageSalaryByJobTitle(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestEmployeeHandler_GetAverageSalaryByJobTitle_MissingParam(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockSvc := &mockEmployeeService{}
	handler := NewEmployeeHandler(mockSvc)

	req := httptest.NewRequest("GET", "/salary-average", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req

	handler.GetAverageSalaryByJobTitle(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}
