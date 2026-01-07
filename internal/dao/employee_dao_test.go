package dao
import ("database/sql"; "testing"; _ "github.com/mattn/go-sqlite3"; "test-assignment/internal/model")
func setupTestDB(t *testing.T) *sql.DB {
	db, _ := sql.Open("sqlite3", ":memory:")
	db.Exec(`CREATE TABLE employees (id INTEGER PRIMARY KEY AUTOINCREMENT, first_name TEXT, last_name TEXT, job_title TEXT, country TEXT, salary INTEGER)`)
	return db
}
func TestEmployeeRepository_Create_Success(t *testing.T) {
	db := setupTestDB(t); defer db.Close()
	repo := NewEmployeeRepository(db)
	emp := &model.Employee{FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}
	if err := repo.Create(emp); err != nil { t.Fatalf("failed: %v", err) }
	if emp.ID == 0 { t.Error("expected ID to be set") }
}

func TestEmployeeRepository_GetByID(t *testing.T) {
	db := setupTestDB(t); defer db.Close()
	repo := NewEmployeeRepository(db)
	emp := &model.Employee{FirstName: "Mahi", LastName: "Kumar", JobTitle: "Developer", Country: "USA", Salary: 70000}
	repo.Create(emp)
	result, err := repo.GetByID(emp.ID)
	if err != nil { t.Fatalf("failed: %v", err) }
	if result.FirstName != "Mahi" { t.Error("wrong employee returned") }
}
