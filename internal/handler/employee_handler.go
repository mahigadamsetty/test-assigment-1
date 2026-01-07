package handler
import ("github.com/gin-gonic/gin"; "test-assignment/internal/model")
type EmployeeService interface { CreateEmployee(employee model.Employee) error }
type EmployeeHandler struct { service EmployeeService }
func NewEmployeeHandler(s EmployeeService) *EmployeeHandler { return &EmployeeHandler{service: s} }
func (h *EmployeeHandler) CreateEmployee(c *gin.Context) { c.JSON(500, gin.H{"error": "not implemented"}) }
