package port

import (
	"context"

	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/google/uuid"
)

type CustomerListFilter struct {
	Page     int
	PageSize int
	Search   string
}

type CustomerRepository interface {
	Create(ctx context.Context, c *domain.Customer) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Customer, error)
	List(ctx context.Context, filter CustomerListFilter) ([]domain.Customer, int, error)
	Update(ctx context.Context, c *domain.Customer) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	ExistsByNationalIDOrEmail(ctx context.Context, nationalID, email string, excludeID *uuid.UUID) (bool, error)
}
