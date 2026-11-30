package dto

import "time"

type CreateCustomerRequest struct {
	NationalID  string  `json:"nationalId" binding:"required,len=13,numeric"`
	FirstName   string  `json:"firstName" binding:"required,max=100"`
	LastName    string  `json:"lastName" binding:"required,max=100"`
	DateOfBirth string  `json:"dateOfBirth" binding:"required"` // YYYY-MM-DD
	Email       string  `json:"email" binding:"required,email,max=200"`
	Phone       *string `json:"phone" binding:"omitempty,min=9,max=10,numeric"`
}

type UpdateCustomerRequest struct {
	NationalID  string  `json:"nationalId" binding:"required,len=13,numeric"`
	FirstName   string  `json:"firstName" binding:"required,max=100"`
	LastName    string  `json:"lastName" binding:"required,max=100"`
	DateOfBirth string  `json:"dateOfBirth" binding:"required"` // YYYY-MM-DD
	Email       string  `json:"email" binding:"required,email,max=200"`
	Phone       *string `json:"phone" binding:"omitempty,min=9,max=10,numeric"`
}

type CustomerResponse struct {
	ID          string     `json:"id"`
	NationalID  string     `json:"nationalId"`
	FirstName   string     `json:"firstName"`
	LastName    string     `json:"lastName"`
	DateOfBirth string     `json:"dateOfBirth"`
	Email       string     `json:"email"`
	Phone       *string    `json:"phone,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
}
