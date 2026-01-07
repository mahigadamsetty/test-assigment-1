package handler
import ("errors"; "net/http"; "github.com/gin-gonic/gin"; "test-assignment/internal/model"; "test-assignment/internal/service")
type EmployeeService interface { CreateEmployee(employee model.Employee) error }
type EmployeeHandler struct { service EmployeeService }
func NewEmployeeHandler(s EmployeeService) *EmployeeHandler { return &EmployeeHandler{service: s} }
func (h *EmployeeHandler) CreateEmployee(c *gin.Context) {
	var emp model.Employee
	if err := c.ShouldBindJSON(&emp); err != nil { c.JSON(400, gin.H{"error": err.Error()}); return }
	if err := h.service.CreateEmployee(emp); err != nil {
		if errors.Is(err, service.ErrInvalidEmployee) { c.JSON(400, gin.H{"error": err.Error()}) } else { c.JSON(500, gin.H{"error": "Internal server error"}) }
		return
	}
	c.JSON(201, gin.H{"message": "Employee created successfully"})
}
