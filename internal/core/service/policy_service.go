package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/dto"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/port"
	"github.com/google/uuid"
)

type PolicyService struct {
	repo         port.PolicyRepository
	customerRepo port.CustomerRepository
	clock        domain.Clock
}

func NewPolicyService(repo port.PolicyRepository, customerRepo port.CustomerRepository, clock domain.Clock) *PolicyService {
	return &PolicyService{repo: repo, customerRepo: customerRepo, clock: clock}
}

func (s *PolicyService) Create(ctx context.Context, req dto.CreatePolicyRequest) (*dto.PolicyResponse, error) {
	customerID, policy, err := s.validateAndBuildPolicy(ctx, req, nil)
	if err != nil {
		return nil, err
	}
	_ = customerID

	now := s.clock.Now()
	policyNumber, err := s.repo.GeneratePolicyNumber(ctx, now)
	if err != nil {
		return nil, domain.Internal("failed to generate policy number", err)
	}

	policy.ID = uuid.New()
	policy.PolicyNumber = policyNumber
	policy.Status = domain.PolicyStatusDraft
	policy.CreatedAt = now

	if err := s.repo.Create(ctx, policy); err != nil {
		return nil, domain.Internal("failed to create policy", err)
	}
	res := mapPolicyResponse(policy)
	return &res, nil
}

func (s *PolicyService) GetByID(ctx context.Context, id uuid.UUID) (*dto.PolicyResponse, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := mapPolicyResponse(p)
	return &res, nil
}

func (s *PolicyService) List(ctx context.Context, filter dto.PolicyListFilterRequest) (*dto.PolicyListResponse, error) {
	page, pageSize := dto.NormalizePage(filter.Page, filter.PageSize)

	var customerID *uuid.UUID
	if filter.CustomerID != "" {
		id, err := uuid.Parse(filter.CustomerID)
		if err != nil {
			return nil, domain.Validation("validation failed", map[string][]string{"customerId": {"invalid uuid"}})
		}
		customerID = &id
	}
	var productType *domain.ProductType
	if filter.ProductType != "" {
		pt := domain.ProductType(filter.ProductType)
		productType = &pt
	}
	var status *domain.PolicyStatus
	if filter.Status != "" {
		st := domain.PolicyStatus(filter.Status)
		status = &st
	}

	items, total, err := s.repo.List(ctx, port.PolicyListFilter{
		Page:        page,
		PageSize:    pageSize,
		Search:      filter.Search,
		CustomerID:  customerID,
		ProductType: productType,
		Status:      status,
	})
	if err != nil {
		return nil, err
	}
	out := make([]dto.PolicyResponse, 0, len(items))
	for i := range items {
		out = append(out, mapPolicyResponse(&items[i]))
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return &dto.PolicyListResponse{
		Items:      out,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}, nil
}

func (s *PolicyService) Update(ctx context.Context, id uuid.UUID, req dto.CreatePolicyRequest) (*dto.PolicyResponse, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Status != domain.PolicyStatusDraft {
		return nil, domain.Conflict("only Draft policy can be updated", map[string][]string{"status": {"only Draft policy can be updated"}})
	}

	_, updated, err := s.validateAndBuildPolicy(ctx, req, &id)
	if err != nil {
		return nil, err
	}

	now := s.clock.Now()
	p.CustomerID = updated.CustomerID
	p.ProductType = updated.ProductType
	p.SumInsured = updated.SumInsured
	p.Premium = updated.Premium
	p.StartDate = updated.StartDate
	p.EndDate = updated.EndDate
	p.UpdatedAt = &now

	if err := s.repo.Update(ctx, p); err != nil {
		return nil, domain.Internal("failed to update policy", err)
	}
	res := mapPolicyResponse(p)
	return &res, nil
}

func (s *PolicyService) Delete(ctx context.Context, id uuid.UUID) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if p.Status != domain.PolicyStatusDraft {
		return domain.Conflict("only Draft policy can be deleted", map[string][]string{"status": {"only Draft policy can be deleted"}})
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return domain.Internal("failed to delete policy", err)
	}
	return nil
}

func (s *PolicyService) Activate(ctx context.Context, id uuid.UUID) (*dto.PolicyResponse, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Status != domain.PolicyStatusDraft {
		return nil, domain.Conflict("only Draft policy can be activated", map[string][]string{"status": {"only Draft policy can be activated"}})
	}

	customer, err := s.customerRepo.GetByID(ctx, p.CustomerID)
	if err != nil {
		return nil, err
	}
	if err := validatePolicyRules(p.ProductType, p.SumInsured, p.Premium, p.StartDate, p.EndDate, customer); err != nil {
		return nil, err
	}

	now := s.clock.Now()
	p.Status = domain.PolicyStatusActive
	p.UpdatedAt = &now
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, domain.Internal("failed to activate policy", err)
	}
	res := mapPolicyResponse(p)
	return &res, nil
}

func (s *PolicyService) Cancel(ctx context.Context, id uuid.UUID, req dto.CancelPolicyRequest) (*dto.PolicyResponse, error) {
	if req.Reason == "" {
		return nil, domain.Validation("validation failed", map[string][]string{"reason": {"cancel reason is required"}})
	}
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Status != domain.PolicyStatusDraft && p.Status != domain.PolicyStatusActive {
		return nil, domain.Conflict("invalid policy state transition", map[string][]string{"status": {"only Draft or Active policy can be cancelled"}})
	}

	now := s.clock.Now()
	p.Status = domain.PolicyStatusCancelled
	p.CancelReason = &req.Reason
	p.UpdatedAt = &now
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, domain.Internal("failed to cancel policy", err)
	}
	res := mapPolicyResponse(p)
	return &res, nil
}

func (s *PolicyService) validateAndBuildPolicy(ctx context.Context, req dto.CreatePolicyRequest, excludeID *uuid.UUID) (uuid.UUID, *domain.Policy, error) {
	_ = excludeID
	customerID, err := uuid.Parse(req.CustomerID)
	if err != nil {
		return uuid.Nil, nil, domain.Validation("validation failed", map[string][]string{"customerId": {"invalid uuid"}})
	}
	customer, err := s.customerRepo.GetByID(ctx, customerID)
	if err != nil {
		return uuid.Nil, nil, err
	}

	productType := domain.ProductType(req.ProductType)
	startDate, err := parseDate(req.StartDate)
	if err != nil {
		return uuid.Nil, nil, domain.Validation("validation failed", map[string][]string{"startDate": {"invalid date format, expected YYYY-MM-DD"}})
	}
	endDate, err := parseDate(req.EndDate)
	if err != nil {
		return uuid.Nil, nil, domain.Validation("validation failed", map[string][]string{"endDate": {"invalid date format, expected YYYY-MM-DD"}})
	}

	if err := validatePolicyRules(productType, req.SumInsured, req.Premium, startDate, endDate, customer); err != nil {
		return uuid.Nil, nil, err
	}

	return customerID, &domain.Policy{
		CustomerID:  customerID,
		ProductType: productType,
		SumInsured:  req.SumInsured,
		Premium:     req.Premium,
		StartDate:   startDate,
		EndDate:     endDate,
	}, nil
}

func validatePolicyRules(productType domain.ProductType, sumInsured, premium float64, startDate, endDate time.Time, customer *domain.Customer) error {
	errs := map[string][]string{}

	if sumInsured <= 0 {
		errs["sumInsured"] = append(errs["sumInsured"], "sumInsured must be greater than 0")
	}
	if premium <= 0 || premium > sumInsured {
		errs["premium"] = append(errs["premium"], "premium must be > 0 and <= sumInsured")
	}
	if !endDate.After(startDate) {
		errs["endDate"] = append(errs["endDate"], "endDate must be after startDate")
	}

	maxEnd := startDate.AddDate(1, 0, 0)
	if productType == domain.ProductTypeLife {
		maxEnd = startDate.AddDate(30, 0, 0)
	}
	if endDate.After(maxEnd) {
		if productType == domain.ProductTypeLife {
			errs["endDate"] = append(errs["endDate"], "Life policy coverage must not exceed 30 years")
		} else {
			errs["endDate"] = append(errs["endDate"], "policy coverage must not exceed 1 year")
		}
	}

	dob := time.Date(customer.DateOfBirth.Year(), customer.DateOfBirth.Month(), customer.DateOfBirth.Day(), 0, 0, 0, 0, time.UTC)
	age := domain.AgeAt(dob, startDate)
	minAge, maxAge := 18, 70
	if productType == domain.ProductTypeTravel {
		minAge, maxAge = 1, 80
	}
	if age < minAge || age > maxAge {
		errs["dateOfBirth"] = append(errs["dateOfBirth"], fmt.Sprintf("age at startDate must be between %d and %d", minAge, maxAge))
	}

	if len(errs) > 0 {
		return domain.Validation("validation failed", errs)
	}
	return nil
}

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func mapPolicyResponse(p *domain.Policy) dto.PolicyResponse {
	return dto.PolicyResponse{
		ID:           p.ID.String(),
		PolicyNumber: p.PolicyNumber,
		CustomerID:   p.CustomerID.String(),
		ProductType:  string(p.ProductType),
		SumInsured:   p.SumInsured,
		Premium:      p.Premium,
		StartDate:    p.StartDate.Format("2006-01-02"),
		EndDate:      p.EndDate.Format("2006-01-02"),
		Status:       string(p.Status),
		CancelReason: p.CancelReason,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}
