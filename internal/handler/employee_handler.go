package handler

import (
	"errors"
	"net/http"
	"strconv"
	"test-assignment/internal/model"
	"test-assignment/internal/service"

	"github.com/gin-gonic/gin"
)

type EmployeeService interface {
	CreateEmployee(employee model.Employee) error
	GetEmployeeByID(id int) (*model.Employee, error)
	GetAllEmployees() ([]model.Employee, error)
	UpdateEmployee(employee model.Employee) error
	DeleteEmployee(id int) error
	CalculateNetSalary(employeeID int) (*model.SalaryCalculation, error)
	GetSalaryStatsByCountry(country string) (*model.SalaryStats, error)
	GetAverageSalaryByJobTitle(jobTitle string) (float64, error)
}

type EmployeeHandler struct {
	service EmployeeService // Dependency injection of service
}

func NewEmployeeHandler(s EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{service: s}
}

func (h *EmployeeHandler) CreateEmployee(c *gin.Context) {
	var emp model.Employee
	if err := c.ShouldBindJSON(&emp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	err := h.service.CreateEmployee(emp)
	if err != nil {
		if errors.Is(err, service.ErrInvalidEmployee) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Employee created successfully"})
}

func (h *EmployeeHandler) GetEmployeeByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid employee ID"})
		return
	}

	emp, err := h.service.GetEmployeeByID(id)
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, emp)
}

func (h *EmployeeHandler) GetAllEmployees(c *gin.Context) {
	employees, err := h.service.GetAllEmployees()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, employees)
}

func (h *EmployeeHandler) UpdateEmployee(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid employee ID"})
		return
	}

	var emp model.Employee
	if err := c.ShouldBindJSON(&emp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	emp.ID = id

	err = h.service.UpdateEmployee(emp)
	if err != nil {
		if errors.Is(err, service.ErrInvalidEmployee) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if errors.Is(err, service.ErrEmployeeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Employee updated successfully"})
}

func (h *EmployeeHandler) DeleteEmployee(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid employee ID"})
		return
	}

	err = h.service.DeleteEmployee(id)
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Employee deleted successfully"})
}

func (h *EmployeeHandler) CalculateNetSalary(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid employee ID"})
		return
	}

	calculation, err := h.service.CalculateNetSalary(id)
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, calculation)
}

func (h *EmployeeHandler) GetSalaryStatsByCountry(c *gin.Context) {
	country := c.Query("country")
	if country == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Country parameter is required"})
		return
	}

	stats, err := h.service.GetSalaryStatsByCountry(country)
	if err != nil {
		if errors.Is(err, service.ErrNoEmployeesFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "No employees found for the given country"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *EmployeeHandler) GetAverageSalaryByJobTitle(c *gin.Context) {
	jobTitle := c.Query("jobTitle")
	if jobTitle == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Job title parameter is required"})
		return
	}

	avgSalary, err := h.service.GetAverageSalaryByJobTitle(jobTitle)
	if err != nil {
		if errors.Is(err, service.ErrNoEmployeesFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "No employees found for the given job title"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"jobTitle":      jobTitle,
		"averageSalary": avgSalary,
	})
}
