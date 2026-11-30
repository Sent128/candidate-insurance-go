package domain

import (
	"time"

	"github.com/google/uuid"
)

type Customer struct {
	ID          uuid.UUID
	NationalID  string
	FirstName   string
	LastName    string
	DateOfBirth time.Time
	Email       string
	Phone       *string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
}
