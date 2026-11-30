package memory

import (
	"context"
	"sync"
	"time"

	"github.com/Sent128/candidate-insurance-go.git/internal/domain"
	"github.com/google/uuid"
)

type CustomerRepository struct {
	mu    sync.RWMutex
	items map[uuid.UUID]domain.Customer
}

func NewCustomerRepository() *CustomerRepository {
	return &CustomerRepository{items: make(map[uuid.UUID]domain.Customer)}
}

func (r *CustomerRepository) Create(_ context.Context, c *domain.Customer) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[c.ID] = *c
	return nil
}

func (r *CustomerRepository) GetByID(_ context.Context, id uuid.UUID) (*domain.Customer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.items[id]
	if !ok || c.DeletedAt != nil {
		return nil, domain.NotFound("customer not found")
	}
	copy := c
	return &copy, nil
}

func (r *CustomerRepository) List(_ context.Context) ([]domain.Customer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Customer, 0, len(r.items))
	for _, c := range r.items {
		if c.DeletedAt == nil {
			out = append(out, c)
		}
	}
	return out, nil
}

func (r *CustomerRepository) Update(_ context.Context, c *domain.Customer) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.items[c.ID]
	if !ok || current.DeletedAt != nil {
		return domain.NotFound("customer not found")
	}
	r.items[c.ID] = *c
	return nil
}

func (r *CustomerRepository) SoftDelete(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.items[id]
	if !ok || c.DeletedAt != nil {
		return domain.NotFound("customer not found")
	}
	now := time.Now().UTC()
	c.DeletedAt = &now
	r.items[id] = c
	return nil
}

func (r *CustomerRepository) ExistsByNationalIDOrEmail(_ context.Context, nationalID, email string, excludeID *uuid.UUID) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.items {
		if c.DeletedAt != nil {
			continue
		}
		if excludeID != nil && c.ID == *excludeID {
			continue
		}
		if c.NationalID == nationalID || c.Email == email {
			return true, nil
		}
	}
	return false, nil
}
