package service

import (
	"database/sql"
	"errors"
	"strings"

	"test-assignment/internal/dao"
	"test-assignment/internal/model"
)

var ErrInvalidEmployee = errors.New("invalid employee data")
var ErrEmployeeNotFound = errors.New("employee not found")
var ErrNoEmployeesFound = errors.New("no employees found for the given criteria")

type EmployeeServiceInterface interface {
	CreateEmployee(employee model.Employee) error
	GetEmployeeByID(id int) (*model.Employee, error)
	GetAllEmployees() ([]model.Employee, error)
	UpdateEmployee(employee model.Employee) error
	DeleteEmployee(id int) error
	CalculateNetSalary(employeeID int) (*model.SalaryCalculation, error)
	GetSalaryStatsByCountry(country string) (*model.SalaryStats, error)
	GetAverageSalaryByJobTitle(jobTitle string) (float64, error)
}

type employeeService struct {
	repo dao.EmployeeRepositoryInterface
}

func NewEmployeeService(repo dao.EmployeeRepositoryInterface) *employeeService {
	return &employeeService{repo: repo}
}

func (s *employeeService) validateEmployee(employee model.Employee) error {
	if strings.TrimSpace(employee.FirstName) == "" {
		return ErrInvalidEmployee
	}

	if strings.TrimSpace(employee.LastName) == "" {
		return ErrInvalidEmployee
	}

	if strings.TrimSpace(employee.JobTitle) == "" {
		return ErrInvalidEmployee
	}

	if strings.TrimSpace(employee.Country) == "" {
		return ErrInvalidEmployee
	}

	if employee.Salary <= 0 {
		return ErrInvalidEmployee
	}

	return nil
}

func (s *employeeService) CreateEmployee(employee model.Employee) error {
	if err := s.validateEmployee(employee); err != nil {
		return err
	}

	return s.repo.Create(&employee)
}

func (s *employeeService) GetEmployeeByID(id int) (*model.Employee, error) {
	if id <= 0 {
		return nil, ErrInvalidEmployee
	}

	emp, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if emp == nil {
		return nil, ErrEmployeeNotFound
	}

	return emp, nil
}

func (s *employeeService) GetAllEmployees() ([]model.Employee, error) {
	return s.repo.GetAll()
}

func (s *employeeService) UpdateEmployee(employee model.Employee) error {
	if employee.ID <= 0 {
		return ErrInvalidEmployee
	}

	if err := s.validateEmployee(employee); err != nil {
		return err
	}

	err := s.repo.Update(&employee)
	if err == sql.ErrNoRows {
		return ErrEmployeeNotFound
	}

	return err
}

func (s *employeeService) DeleteEmployee(id int) error {
	if id <= 0 {
		return ErrInvalidEmployee
	}

	err := s.repo.Delete(id)
	if err == sql.ErrNoRows {
		return ErrEmployeeNotFound
	}

	return err
}

func (s *employeeService) CalculateNetSalary(employeeID int) (*model.SalaryCalculation, error) {
	if employeeID <= 0 {
		return nil, ErrInvalidEmployee
	}

	emp, err := s.repo.GetByID(employeeID)
	if err != nil {
		return nil, err
	}

	if emp == nil {
		return nil, ErrEmployeeNotFound
	}

	var tdsRate float64
	switch emp.Country {
	case "India":
		tdsRate = 0.10 // 10%
	case "United States", "USA":
		tdsRate = 0.12 // 12%
	default:
		tdsRate = 0.0 // No deductions
	}

	grossSalary := float64(emp.Salary)
	tdsAmount := grossSalary * tdsRate
	netSalary := grossSalary - tdsAmount

	return &model.SalaryCalculation{
		EmployeeID:  emp.ID,
		GrossSalary: emp.Salary,
		TDSRate:     tdsRate * 100, // Convert to percentage
		TDSAmount:   tdsAmount,
		NetSalary:   netSalary,
		Country:     emp.Country,
	}, nil
}

func (s *employeeService) GetSalaryStatsByCountry(country string) (*model.SalaryStats, error) {
	if strings.TrimSpace(country) == "" {
		return nil, ErrInvalidEmployee
	}

	stats, err := s.repo.GetSalaryStatsByCountry(country)
	if err != nil {
		return nil, err
	}

	if stats == nil {
		return nil, ErrNoEmployeesFound
	}

	return stats, nil
}

func (s *employeeService) GetAverageSalaryByJobTitle(jobTitle string) (float64, error) {
	if strings.TrimSpace(jobTitle) == "" {
		return 0, ErrInvalidEmployee
	}

	avgSalary, err := s.repo.GetAverageSalaryByJobTitle(jobTitle)
	if err != nil {
		return 0, err
	}

	if avgSalary == 0 {
		return 0, ErrNoEmployeesFound
	}

	return avgSalary, nil
}
