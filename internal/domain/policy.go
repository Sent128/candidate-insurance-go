package domain

import (
	"time"

	"github.com/google/uuid"
)

type ProductType string

type PolicyStatus string

const (
	ProductTypeLife   ProductType = "Life"
	ProductTypeHealth ProductType = "Health"
	ProductTypeMotor  ProductType = "Motor"
	ProductTypeTravel ProductType = "Travel"

	PolicyStatusDraft     PolicyStatus = "Draft"
	PolicyStatusActive    PolicyStatus = "Active"
	PolicyStatusCancelled PolicyStatus = "Cancelled"
	PolicyStatusExpired   PolicyStatus = "Expired"
)

type Policy struct {
	ID           uuid.UUID
	PolicyNumber string
	CustomerID   uuid.UUID
	ProductType  ProductType
	SumInsured   float64
	Premium      float64
	StartDate    time.Time
	EndDate      time.Time
	Status       PolicyStatus
	CancelReason *string
	CreatedAt    time.Time
	UpdatedAt    *time.Time
	DeletedAt    *time.Time
}

func CanTransitionPolicy(from, to PolicyStatus) bool {
	switch {
	case from == PolicyStatusDraft && to == PolicyStatusActive:
		return true
	case from == PolicyStatusDraft && to == PolicyStatusCancelled:
		return true
	case from == PolicyStatusActive && to == PolicyStatusCancelled:
		return true
	case from == PolicyStatusActive && to == PolicyStatusExpired:
		return true
	default:
		return false
	}
}

func AgeAt(dob time.Time, at time.Time) int {
	dobY, dobM, dobD := dob.Date()
	atY, atM, atD := at.Date()
	age := atY - dobY
	if atM < dobM || (atM == dobM && atD < dobD) {
		age--
	}
	return age
}
