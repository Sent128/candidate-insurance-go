package port

import (
	"context"
	"time"

	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/google/uuid"
)

type PolicyListFilter struct {
	Page        int
	PageSize    int
	Search      string
	CustomerID  *uuid.UUID
	ProductType *domain.ProductType
	Status      *domain.PolicyStatus
}

type PolicyRepository interface {
	Create(ctx context.Context, p *domain.Policy) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Policy, error)
	List(ctx context.Context, filter PolicyListFilter) ([]domain.Policy, int, error)
	Update(ctx context.Context, p *domain.Policy) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	GeneratePolicyNumber(ctx context.Context, now time.Time) (string, error)
	HasActiveByCustomerID(ctx context.Context, customerID uuid.UUID) (bool, error)
}
