package dao

import (
	"database/sql"

	"test-assignment/internal/model"
)

type EmployeeRepositoryInterface interface {
	Create(emp *model.Employee) error
	GetByID(id int) (*model.Employee, error)
	GetAll() ([]model.Employee, error)
	Update(emp *model.Employee) error
	Delete(id int) error
	GetSalaryStatsByCountry(country string) (*model.SalaryStats, error)
	GetAverageSalaryByJobTitle(jobTitle string) (float64, error)
}

type EmployeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) EmployeeRepositoryInterface {
	return &EmployeeRepository{db: db}
}

func (r *EmployeeRepository) Create(emp *model.Employee) error {
	query := `
	INSERT INTO employees (first_name, last_name, job_title, country, salary)
	VALUES (?, ?, ?, ?, ?)
	`

	result, err := r.db.Exec(
		query,
		emp.FirstName,
		emp.LastName,
		emp.JobTitle,
		emp.Country,
		emp.Salary,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	emp.ID = int(id)
	return nil
}

func (r *EmployeeRepository) GetByID(id int) (*model.Employee, error) {
	query := `
	SELECT id, first_name, last_name, job_title, country, salary
	FROM employees
	WHERE id = ?
	`

	var emp model.Employee
	err := r.db.QueryRow(query, id).Scan(
		&emp.ID,
		&emp.FirstName,
		&emp.LastName,
		&emp.JobTitle,
		&emp.Country,
		&emp.Salary,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &emp, nil
}

func (r *EmployeeRepository) GetAll() ([]model.Employee, error) {
	query := `
	SELECT id, first_name, last_name, job_title, country, salary
	FROM employees
	ORDER BY id
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []model.Employee
	for rows.Next() {
		var emp model.Employee
		err := rows.Scan(
			&emp.ID,
			&emp.FirstName,
			&emp.LastName,
			&emp.JobTitle,
			&emp.Country,
			&emp.Salary,
		)
		if err != nil {
			return nil, err
		}
		employees = append(employees, emp)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return employees, nil
}

func (r *EmployeeRepository) Update(emp *model.Employee) error {
	query := `
	UPDATE employees
	SET first_name = ?, last_name = ?, job_title = ?, country = ?, salary = ?
	WHERE id = ?
	`

	result, err := r.db.Exec(
		query,
		emp.FirstName,
		emp.LastName,
		emp.JobTitle,
		emp.Country,
		emp.Salary,
		emp.ID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *EmployeeRepository) Delete(id int) error {
	query := `DELETE FROM employees WHERE id = ?`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *EmployeeRepository) GetSalaryStatsByCountry(country string) (*model.SalaryStats, error) {
	query := `
	SELECT 
		MIN(salary) as min_salary,
		MAX(salary) as max_salary,
		AVG(salary) as avg_salary
	FROM employees
	WHERE country = ?
	`

	var stats model.SalaryStats
	var minSalary sql.NullInt64
	var maxSalary sql.NullInt64
	var avgSalary sql.NullFloat64

	err := r.db.QueryRow(query, country).Scan(
		&minSalary,
		&maxSalary,
		&avgSalary,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	// If no employees found for this country, return nil
	if !minSalary.Valid || !maxSalary.Valid || !avgSalary.Valid {
		return nil, nil
	}

	stats.Country = country
	stats.MinSalary = int(minSalary.Int64)
	stats.MaxSalary = int(maxSalary.Int64)
	stats.AverageSalary = avgSalary.Float64

	return &stats, nil
}

func (r *EmployeeRepository) GetAverageSalaryByJobTitle(jobTitle string) (float64, error) {
	query := `
	SELECT AVG(salary) as avg_salary
	FROM employees
	WHERE job_title = ?
	`

	var avgSalary sql.NullFloat64
	err := r.db.QueryRow(query, jobTitle).Scan(&avgSalary)

	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	if avgSalary.Valid {
		return avgSalary.Float64, nil
	}

	return 0, nil
}
