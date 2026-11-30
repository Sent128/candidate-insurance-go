package service

import (
	"context"
	"strings"

		"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/port"
	"github.com/google/uuid"
)

type CustomerService struct {
	repo       port.CustomerRepository
	policyRepo port.PolicyRepository
	clock      domain.Clock
}

func NewCustomerService(repo port.CustomerRepository, policyRepo port.PolicyRepository, clock domain.Clock) *CustomerService {
	return &CustomerService{repo: repo, policyRepo: policyRepo, clock: clock}
}

func (s *CustomerService) Create(ctx context.Context, req CreateCustomerInput) (*CustomerOutput, error) {
	if err := validateNationalID(req.NationalID); err != nil {
		return nil, err
	}
	dob, err := parseDate(req.DateOfBirth)
	if err != nil {
		return nil, domain.Validation("validation failed", map[string][]string{"dateOfBirth": {"invalid date format, expected YYYY-MM-DD"}})
	}
	if dob.After(s.clock.Now().UTC()) {
		return nil, domain.Validation("validation failed", map[string][]string{"dateOfBirth": {"dateOfBirth must not be in the future"}})
	}
	exists, err := s.repo.ExistsByNationalIDOrEmail(ctx, req.NationalID, req.Email, nil)
	if err != nil {
		return nil, domain.Internal("failed to check customer uniqueness", err)
	}
	if exists {
		return nil, domain.Conflict("customer already exists", map[string][]string{
			"nationalId": {"nationalId or email already exists"},
		})
	}

	now := s.clock.Now()
	c := &domain.Customer{
		ID:          uuid.New(),
		NationalID:  req.NationalID,
		FirstName:   strings.TrimSpace(req.FirstName),
		LastName:    strings.TrimSpace(req.LastName),
		DateOfBirth: dob,
		Email:       strings.TrimSpace(req.Email),
		Phone:       req.Phone,
		CreatedAt:   now,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, domain.Internal("failed to create customer", err)
	}
	res := mapCustomerResponse(c)
	return &res, nil
}

func (s *CustomerService) GetByID(ctx context.Context, id uuid.UUID) (*CustomerOutput, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := mapCustomerResponse(c)
	return &res, nil
}

func (s *CustomerService) List(ctx context.Context, filter ListFilterInput) (*CustomerListOutput, error) {
	page, pageSize := NormalizePage(filter.Page, filter.PageSize)
	items, total, err := s.repo.List(ctx, port.CustomerListFilter{Page: page, PageSize: pageSize, Search: filter.Search})
	if err != nil {
		return nil, err
	}
	res := make([]CustomerOutput, 0, len(items))
	for i := range items {
		res = append(res, mapCustomerResponse(&items[i]))
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return &CustomerListOutput{
		Items:      res,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}, nil
}

func (s *CustomerService) Update(ctx context.Context, id uuid.UUID, req UpdateCustomerInput) (*CustomerOutput, error) {
	if err := validateNationalID(req.NationalID); err != nil {
		return nil, err
	}
	dob, err := parseDate(req.DateOfBirth)
	if err != nil {
		return nil, domain.Validation("validation failed", map[string][]string{"dateOfBirth": {"invalid date format, expected YYYY-MM-DD"}})
	}
	if dob.After(s.clock.Now().UTC()) {
		return nil, domain.Validation("validation failed", map[string][]string{"dateOfBirth": {"dateOfBirth must not be in the future"}})
	}
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	exists, err := s.repo.ExistsByNationalIDOrEmail(ctx, req.NationalID, req.Email, &id)
	if err != nil {
		return nil, domain.Internal("failed to check customer uniqueness", err)
	}
	if exists {
		return nil, domain.Conflict("customer already exists", map[string][]string{
			"nationalId": {"nationalId or email already exists"},
		})
	}

	now := s.clock.Now()
	c.NationalID = req.NationalID
	c.FirstName = strings.TrimSpace(req.FirstName)
	c.LastName = strings.TrimSpace(req.LastName)
	c.DateOfBirth = dob
	c.Email = strings.TrimSpace(req.Email)
	c.Phone = req.Phone
	c.UpdatedAt = &now

	if err := s.repo.Update(ctx, c); err != nil {
		return nil, domain.Internal("failed to update customer", err)
	}
	res := mapCustomerResponse(c)
	return &res, nil
}

func (s *CustomerService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}
	hasActive, err := s.policyRepo.HasActiveByCustomerID(ctx, id)
	if err != nil {
		return domain.Internal("failed to check active policies", err)
	}
	if hasActive {
		return domain.Conflict("cannot delete customer with active policies", map[string][]string{
			"customerId": {"customer has active policies"},
		})
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return domain.Internal("failed to delete customer", err)
	}
	return nil
}

func validateNationalID(id string) error {
	if len(id) != 13 {
		return domain.Validation("validation failed", map[string][]string{"nationalId": {"nationalId must be 13 digits"}})
	}
	sum := 0
	for i := 0; i < 12; i++ {
		d := int(id[i] - '0')
		if d < 0 || d > 9 {
			return domain.Validation("validation failed", map[string][]string{"nationalId": {"nationalId must contain only digits"}})
		}
		sum += d * (13 - i)
	}
	check := (11 - (sum % 11)) % 10
	last := int(id[12] - '0')
	if last < 0 || last > 9 || check != last {
		return domain.Validation("validation failed", map[string][]string{"nationalId": {"nationalId checksum is invalid"}})
	}
	return nil
}

func mapCustomerResponse(c *domain.Customer) CustomerOutput {
	return CustomerOutput{
		ID:          c.ID.String(),
		NationalID:  c.NationalID,
		FirstName:   c.FirstName,
		LastName:    c.LastName,
		DateOfBirth: c.DateOfBirth.Format("2006-01-02"),
		Email:       c.Email,
		Phone:       c.Phone,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}
