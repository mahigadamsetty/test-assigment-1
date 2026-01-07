package router
import ("github.com/gin-gonic/gin"; "test-assignment/internal/handler")
func NewRouter(h *handler.EmployeeHandler) *gin.Engine {
	r := gin.New(); r.Use(gin.Logger(), gin.Recovery())
	v1 := r.Group("/api/v1")
	v1.POST("/employees", h.CreateEmployee)
	v1.GET("/employees/:id", h.GetEmployeeByID)
	return r
}
