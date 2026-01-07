package model

type Employee struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	JobTitle  string `json:"jobTitle"`
	Country   string `json:"country"`
	Salary    int    `json:"salary"`
}

type SalaryStats struct {
	Country       string  `json:"country"`
	MinSalary     int     `json:"minSalary"`
	MaxSalary     int     `json:"maxSalary"`
	AverageSalary float64 `json:"averageSalary"`
}

type SalaryCalculation struct {
	EmployeeID  int     `json:"employeeId"`
	GrossSalary int     `json:"grossSalary"`
	TDSRate     float64 `json:"tdsRate"`
	TDSAmount   float64 `json:"tdsAmount"`
	NetSalary   float64 `json:"netSalary"`
	Country     string  `json:"country"`
}
