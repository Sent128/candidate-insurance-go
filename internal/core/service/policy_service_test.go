package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/Sent128/candidate-insurance-go.git/internal/core/service"
	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/dto"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/out/persistence/memory"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func setupPolicyService(t *testing.T) (*service.PolicyService, *service.CustomerService, domain.Clock) {
	t.Helper()
	clock := fixedClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	customerRepo := memory.NewCustomerRepository()
	policyRepo := memory.NewPolicyRepository()
	customerSvc := service.NewCustomerService(customerRepo, clock)
	policySvc := service.NewPolicyService(policyRepo, customerRepo, clock)
	return policySvc, customerSvc, clock
}

func createTestCustomer(t *testing.T, svc *service.CustomerService) *dto.CustomerResponse {
	t.Helper()
	res, err := svc.Create(context.Background(), dto.CreateCustomerRequest{
		NationalID:  "1234567890121",
		FirstName:   "John",
		LastName:    "Doe",
		DateOfBirth: "1990-01-01",
		Email:       "john@example.com",
	})
	require.NoError(t, err)
	return res
}

func TestPolicyService_Create_Success(t *testing.T) {
	policySvc, customerSvc, _ := setupPolicyService(t)
	c := createTestCustomer(t, customerSvc)

	res, err := policySvc.Create(context.Background(), dto.CreatePolicyRequest{
		CustomerID:  c.ID,
		ProductType: "Health",
		SumInsured:  100000,
		Premium:     1000,
		StartDate:   "2026-01-01",
		EndDate:     "2026-12-31",
	})
	require.NoError(t, err)
	require.Equal(t, "Draft", res.Status)
	require.Equal(t, "POL-20260101-0001", res.PolicyNumber)
}

func TestPolicyService_Create_PremiumExceedsSumInsured(t *testing.T) {
	policySvc, customerSvc, _ := setupPolicyService(t)
	c := createTestCustomer(t, customerSvc)

	_, err := policySvc.Create(context.Background(), dto.CreatePolicyRequest{
		CustomerID:  c.ID,
		ProductType: "Health",
		SumInsured:  1000,
		Premium:     2000,
		StartDate:   "2026-01-01",
		EndDate:     "2026-12-31",
	})
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrorKindValidation, appErr.Kind)
	require.Contains(t, appErr.Errors, "premium")
}

func TestPolicyService_Create_AgeOutOfRange(t *testing.T) {
	policySvc, customerSvc, _ := setupPolicyService(t)
	c := createTestCustomer(t, customerSvc) // born 1990, age 36 at 2026 - ok for Health

	_, err := policySvc.Create(context.Background(), dto.CreatePolicyRequest{
		CustomerID:  c.ID,
		ProductType: "Health",
		SumInsured:  100000,
		Premium:     1000,
		StartDate:   "2005-01-01", // age 15
		EndDate:     "2005-12-31",
	})
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrorKindValidation, appErr.Kind)
	require.Contains(t, appErr.Errors, "dateOfBirth")
}

func TestPolicyService_Update_OnlyDraft(t *testing.T) {
	policySvc, customerSvc, _ := setupPolicyService(t)
	c := createTestCustomer(t, customerSvc)
	p, err := policySvc.Create(context.Background(), dto.CreatePolicyRequest{
		CustomerID: c.ID, ProductType: "Health", SumInsured: 100000, Premium: 1000,
		StartDate: "2026-01-01", EndDate: "2026-12-31",
	})
	require.NoError(t, err)
	_, err = policySvc.Activate(context.Background(), mustUUID(p.ID))
	require.NoError(t, err)

	_, err = policySvc.Update(context.Background(), mustUUID(p.ID), dto.CreatePolicyRequest{
		CustomerID: c.ID, ProductType: "Health", SumInsured: 100000, Premium: 1000,
		StartDate: "2026-01-01", EndDate: "2026-12-31",
	})
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrorKindConflict, appErr.Kind)
}

func TestPolicyService_Cancel_RequiresReason(t *testing.T) {
	policySvc, customerSvc, _ := setupPolicyService(t)
	c := createTestCustomer(t, customerSvc)
	p, err := policySvc.Create(context.Background(), dto.CreatePolicyRequest{
		CustomerID: c.ID, ProductType: "Health", SumInsured: 100000, Premium: 1000,
		StartDate: "2026-01-01", EndDate: "2026-12-31",
	})
	require.NoError(t, err)

	_, err = policySvc.Cancel(context.Background(), mustUUID(p.ID), dto.CancelPolicyRequest{Reason: ""})
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrorKindValidation, appErr.Kind)
}

func mustUUID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		panic(err)
	}
	return id
}
