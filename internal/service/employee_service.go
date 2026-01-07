package service
import ("errors"; "test-assignment/internal/dao"; "test-assignment/internal/model")
var ErrInvalidEmployee = errors.New("invalid employee data")
type EmployeeServiceInterface interface { CreateEmployee(employee model.Employee) error }
type employeeService struct { repo dao.EmployeeRepositoryInterface }
func NewEmployeeService(repo dao.EmployeeRepositoryInterface) *employeeService { return &employeeService{repo: repo} }
func (s *employeeService) CreateEmployee(employee model.Employee) error { return s.repo.Create(&employee) }
