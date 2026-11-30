package memory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Sent128/candidate-insurance-go.git/internal/domain"
	"github.com/google/uuid"
)

type PolicyRepository struct {
	mu       sync.RWMutex
	items    map[uuid.UUID]domain.Policy
	counters map[string]int // yyyyMMdd -> last number
}

func NewPolicyRepository() *PolicyRepository {
	return &PolicyRepository{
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

func (r *PolicyRepository) List(_ context.Context) ([]domain.Policy, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Policy, 0, len(r.items))
	for _, p := range r.items {
		if p.DeletedAt == nil {
			out = append(out, p)
		}
	}
	return out, nil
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
	now := time.Now().UTC()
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
