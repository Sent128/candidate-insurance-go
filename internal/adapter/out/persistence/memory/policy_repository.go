package memory

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/port"
	"github.com/google/uuid"
)

type PolicyRepository struct {
	mu       sync.RWMutex
	clock    domain.Clock
	items    map[uuid.UUID]domain.Policy
	counters map[string]int // yyyyMMdd -> last number
}

func NewPolicyRepository(clock domain.Clock) *PolicyRepository {
	return &PolicyRepository{
		clock:    clock,
		items:    make(map[uuid.UUID]domain.Policy),
		counters: make(map[string]int),
	}
}

func (r *PolicyRepository) Create(_ context.Context, p *domain.Policy) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[p.ID] = *p
	return nil
}

func (r *PolicyRepository) GetByID(_ context.Context, id uuid.UUID) (*domain.Policy, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.items[id]
	if !ok || p.DeletedAt != nil {
		return nil, domain.NotFound("policy not found")
	}
	copy := p
	return &copy, nil
}

func (r *PolicyRepository) List(_ context.Context, filter port.PolicyListFilter) ([]domain.Policy, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Policy, 0, len(r.items))
	search := strings.ToLower(strings.TrimSpace(filter.Search))
	for _, p := range r.items {
		if p.DeletedAt != nil {
			continue
		}
		if filter.CustomerID != nil && p.CustomerID != *filter.CustomerID {
			continue
		}
		if filter.ProductType != nil && p.ProductType != *filter.ProductType {
			continue
		}
		if filter.Status != nil && p.Status != *filter.Status {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(p.PolicyNumber), search) {
			continue
		}
		out = append(out, p)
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
		return []domain.Policy{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return out[start:end], total, nil
}

func (r *PolicyRepository) Update(_ context.Context, p *domain.Policy) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cur, ok := r.items[p.ID]
	if !ok || cur.DeletedAt != nil {
		return domain.NotFound("policy not found")
	}
	r.items[p.ID] = *p
	return nil
}

func (r *PolicyRepository) SoftDelete(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.items[id]
	if !ok || p.DeletedAt != nil {
		return domain.NotFound("policy not found")
	}
	now := r.clock.Now().UTC()
	p.DeletedAt = &now
	r.items[id] = p
	return nil
}

func (r *PolicyRepository) GeneratePolicyNumber(_ context.Context, now time.Time) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	dateKey := now.UTC().Format("20060102")
	r.counters[dateKey]++
	n := r.counters[dateKey]
	return fmt.Sprintf("POL-%s-%04d", dateKey, n), nil
}

func (r *PolicyRepository) HasActiveByCustomerID(_ context.Context, customerID uuid.UUID) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, p := range r.items {
		if p.DeletedAt == nil && p.CustomerID == customerID && p.Status == domain.PolicyStatusActive {
			return true, nil
		}
	}
	return false, nil
}
