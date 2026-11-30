package memory

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/port"
	"github.com/google/uuid"
)

type CustomerRepository struct {
	mu    sync.RWMutex
	clock domain.Clock
	items map[uuid.UUID]domain.Customer
}

func NewCustomerRepository(clock domain.Clock) *CustomerRepository {
	return &CustomerRepository{clock: clock, items: make(map[uuid.UUID]domain.Customer)}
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

func (r *CustomerRepository) List(_ context.Context, filter port.CustomerListFilter) ([]domain.Customer, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Customer, 0, len(r.items))
	search := strings.ToLower(strings.TrimSpace(filter.Search))
	for _, c := range r.items {
		if c.DeletedAt != nil {
			continue
		}
		if search != "" {
			hay := strings.ToLower(c.FirstName + " " + c.LastName + " " + c.Email + " " + c.NationalID)
			if !strings.Contains(hay, search) {
				continue
			}
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID.String() > out[j].ID.String()
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	total := len(out)
	page, pageSize := filter.Page, filter.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start > total {
		return []domain.Customer{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return out[start:end], total, nil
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
	now := r.clock.Now().UTC()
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
