package handler
import ("bytes"; "encoding/json"; "net/http"; "net/http/httptest"; "testing"; "github.com/gin-gonic/gin"; "test-assignment/internal/model")
type mockEmployeeService struct { createFn func(model.Employee) error }
func (m *mockEmployeeService) CreateEmployee(emp model.Employee) error {
	if m.createFn != nil { return m.createFn(emp) }
	return nil
}
func TestEmployeeHandler_CreateEmployee_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewEmployeeHandler(&mockEmployeeService{})
	emp := model.Employee{FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}
	body, _ := json.Marshal(emp)
	req, _ := http.NewRequest("POST", "/employees", bytes.NewBuffer(body))
	w := httptest.NewRecorder()
	router := gin.New(); router.POST("/employees", handler.CreateEmployee); router.ServeHTTP(w, req)
	if w.Code != 201 { t.Errorf("expected 201, got %d", w.Code) }
}
