package dao
import ("database/sql"; "test-assignment/internal/model")
type EmployeeRepositoryInterface interface { Create(emp *model.Employee) error }
type EmployeeRepository struct { db *sql.DB }
func NewEmployeeRepository(db *sql.DB) *EmployeeRepository { return &EmployeeRepository{db: db} }
func (r *EmployeeRepository) Create(emp *model.Employee) error { return nil }
