package service

import "time"

type CreateCustomerInput struct {
	NationalID  string
	FirstName   string
	LastName    string
	DateOfBirth string
	Email       string
	Phone       *string
}

type UpdateCustomerInput = CreateCustomerInput

type CustomerOutput struct {
	ID          string
	NationalID  string
	FirstName   string
	LastName    string
	DateOfBirth string
	Email       string
	Phone       *string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

type ListFilterInput struct {
	Page     int
	PageSize int
	Search   string
}

type CustomerListOutput struct {
	Items      []CustomerOutput
	Page       int
	PageSize   int
	TotalItems int
	TotalPages int
}

type CreatePolicyInput struct {
	CustomerID  string
	ProductType string
	SumInsured  float64
	Premium     float64
	StartDate   string
	EndDate     string
}

type UpdatePolicyInput = CreatePolicyInput

type CancelPolicyInput struct {
	Reason string
}

type PolicyOutput struct {
	ID           string
	PolicyNumber string
	CustomerID   string
	ProductType  string
	SumInsured   float64
	Premium      float64
	StartDate    string
	EndDate      string
	Status       string
	CancelReason *string
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}

type PolicyListFilterInput struct {
	Page        int
	PageSize    int
	Search      string
	CustomerID  string
	ProductType string
	Status      string
}

type PolicyListOutput struct {
	Items      []PolicyOutput
	Page       int
	PageSize   int
	TotalItems int
	TotalPages int
}

func NormalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
