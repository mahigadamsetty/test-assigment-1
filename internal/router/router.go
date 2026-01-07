package router

import (
	"github.com/gin-gonic/gin"

	"test-assignment/internal/handler"
)

func NewRouter(employeeHandler *handler.EmployeeHandler) *gin.Engine {
	r := gin.New()

	// middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// routes
	v1 := r.Group("/api/v1")
	{
		// Employee routes
		v1.POST("/employees", employeeHandler.CreateEmployee)
		v1.GET("/employees", employeeHandler.GetAllEmployees)
		v1.GET("/employees/:id", employeeHandler.GetEmployeeByID)
		v1.PUT("/employees/:id", employeeHandler.UpdateEmployee)
		v1.DELETE("/employees/:id", employeeHandler.DeleteEmployee)

		// Salary routes
		v1.GET("/employees/:id/salary", employeeHandler.CalculateNetSalary)
		v1.GET("/salary-stats", employeeHandler.GetSalaryStatsByCountry)
		v1.GET("/salary-average", employeeHandler.GetAverageSalaryByJobTitle)
	}

	return r
}
