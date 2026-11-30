package dto

import "time"

type CreatePolicyRequest struct {
	CustomerID  string  `json:"customerId" binding:"required,uuid"`
	ProductType string  `json:"productType" binding:"required,oneof=Life Health Motor Travel"`
	SumInsured  float64 `json:"sumInsured" binding:"required,gt=0"`
	Premium     float64 `json:"premium" binding:"required,gt=0"`
	StartDate   string  `json:"startDate" binding:"required"` // YYYY-MM-DD
	EndDate     string  `json:"endDate" binding:"required"`   // YYYY-MM-DD
}

type UpdatePolicyRequest = CreatePolicyRequest

type CancelPolicyRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type PolicyResponse struct {
	ID           string     `json:"id"`
	PolicyNumber string     `json:"policyNumber"`
	CustomerID   string     `json:"customerId"`
	ProductType  string     `json:"productType"`
	SumInsured   float64    `json:"sumInsured"`
	Premium      float64    `json:"premium"`
	StartDate    string     `json:"startDate"`
	EndDate      string     `json:"endDate"`
	Status       string     `json:"status"`
	CancelReason *string    `json:"cancelReason,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    *time.Time `json:"updatedAt,omitempty"`
}

type PolicyListFilterRequest struct {
	Page        int    `form:"page" json:"page"`
	PageSize    int    `form:"pageSize" json:"pageSize"`
	Search      string `form:"search" json:"search"`
	CustomerID  string `form:"customerId" json:"customerId"`
	ProductType string `form:"productType" json:"productType"`
	Status      string `form:"status" json:"status"`
}
