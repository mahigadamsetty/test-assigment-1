package service
import ("database/sql"; "errors"; "strings"; "test-assignment/internal/dao"; "test-assignment/internal/model")
var ErrInvalidEmployee = errors.New("invalid employee data")
var ErrEmployeeNotFound = errors.New("employee not found")
type EmployeeServiceInterface interface {
	CreateEmployee(employee model.Employee) error
	GetEmployeeByID(id int) (*model.Employee, error)
}
type employeeService struct { repo dao.EmployeeRepositoryInterface }
func NewEmployeeService(repo dao.EmployeeRepositoryInterface) *employeeService { return &employeeService{repo: repo} }
func (s *employeeService) validateEmployee(e model.Employee) error {
	if strings.TrimSpace(e.FirstName) == "" || strings.TrimSpace(e.LastName) == "" ||
		strings.TrimSpace(e.JobTitle) == "" || strings.TrimSpace(e.Country) == "" || e.Salary <= 0 {
		return ErrInvalidEmployee
	}
	return nil
}
func (s *employeeService) CreateEmployee(employee model.Employee) error {
	if err := s.validateEmployee(employee); err != nil { return err }
	return s.repo.Create(&employee)
}
func (s *employeeService) GetEmployeeByID(id int) (*model.Employee, error) {
	if id <= 0 { return nil, ErrInvalidEmployee }
	emp, err := s.repo.GetByID(id)
	if err != nil { return nil, err }
	if emp == nil { return nil, ErrEmployeeNotFound }
	return emp, nil
}
