package dao
import ("database/sql"; "test-assignment/internal/model")
type EmployeeRepositoryInterface interface {
	Create(emp *model.Employee) error
	GetByID(id int) (*model.Employee, error)
}
type EmployeeRepository struct { db *sql.DB }
func NewEmployeeRepository(db *sql.DB) *EmployeeRepository { return &EmployeeRepository{db: db} }
func (r *EmployeeRepository) Create(emp *model.Employee) error {
	result, err := r.db.Exec(`INSERT INTO employees (first_name, last_name, job_title, country, salary) VALUES (?, ?, ?, ?, ?)`,
		emp.FirstName, emp.LastName, emp.JobTitle, emp.Country, emp.Salary)
	if err != nil { return err }
	id, _ := result.LastInsertId(); emp.ID = int(id); return nil
}
func (r *EmployeeRepository) GetByID(id int) (*model.Employee, error) {
	emp := &model.Employee{}
	err := r.db.QueryRow(`SELECT id, first_name, last_name, job_title, country, salary FROM employees WHERE id = ?`, id).
		Scan(&emp.ID, &emp.FirstName, &emp.LastName, &emp.JobTitle, &emp.Country, &emp.Salary)
	if err == sql.ErrNoRows { return nil, nil }
	if err != nil { return nil, err }
	return emp, nil
}
