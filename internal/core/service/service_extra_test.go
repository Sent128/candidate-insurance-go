package service_test

import (
	"context"
	"testing"

	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/service"
	"github.com/stretchr/testify/require"
)

func TestCustomerService_Delete_WithActivePolicy_ShouldConflict(t *testing.T) {
	policySvc, customerSvc, _ := setupPolicyService(t)
	c := createTestCustomer(t, customerSvc)
	p, err := policySvc.Create(context.Background(), service.CreatePolicyInput{
		CustomerID: c.ID, ProductType: "Health", SumInsured: 100000, Premium: 1000,
		StartDate: "2026-01-01", EndDate: "2026-12-31",
	})
	require.NoError(t, err)
	_, err = policySvc.Activate(context.Background(), mustUUID(p.ID))
	require.NoError(t, err)

	err = customerSvc.Delete(context.Background(), mustUUID(c.ID))
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrorKindConflict, appErr.Kind)
}

func TestCustomerService_Create_FutureDOB_ShouldFail(t *testing.T) {
	_, customerSvc, _ := setupPolicyService(t)
	_, err := customerSvc.Create(context.Background(), service.CreateCustomerInput{
		NationalID:  "1234567890121",
		FirstName:   "John",
		LastName:    "Doe",
		DateOfBirth: "2099-01-01",
		Email:       "john@example.com",
	})
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrorKindValidation, appErr.Kind)
	require.Contains(t, appErr.Errors, "dateOfBirth")
}

func TestPolicyService_ActivateAndCancel_Success(t *testing.T) {
	policySvc, customerSvc, _ := setupPolicyService(t)
	c := createTestCustomer(t, customerSvc)
	p, err := policySvc.Create(context.Background(), service.CreatePolicyInput{
		CustomerID: c.ID, ProductType: "Health", SumInsured: 100000, Premium: 1000,
		StartDate: "2026-01-01", EndDate: "2026-12-31",
	})
	require.NoError(t, err)

	active, err := policySvc.Activate(context.Background(), mustUUID(p.ID))
	require.NoError(t, err)
	require.Equal(t, "Active", active.Status)

	cancelled, err := policySvc.Cancel(context.Background(), mustUUID(p.ID), service.CancelPolicyInput{Reason: "customer request"})
	require.NoError(t, err)
	require.Equal(t, "Cancelled", cancelled.Status)
	require.NotNil(t, cancelled.CancelReason)
}

func TestPolicyService_DeleteDraft_Success(t *testing.T) {
	policySvc, customerSvc, _ := setupPolicyService(t)
	c := createTestCustomer(t, customerSvc)
	p, err := policySvc.Create(context.Background(), service.CreatePolicyInput{
		CustomerID: c.ID, ProductType: "Health", SumInsured: 100000, Premium: 1000,
		StartDate: "2026-01-01", EndDate: "2026-12-31",
	})
	require.NoError(t, err)

	err = policySvc.Delete(context.Background(), mustUUID(p.ID))
	require.NoError(t, err)

	_, err = policySvc.GetByID(context.Background(), mustUUID(p.ID))
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrorKindNotFound, appErr.Kind)
}

func TestPolicyService_List_Pagination(t *testing.T) {
	policySvc, customerSvc, _ := setupPolicyService(t)
	c := createTestCustomer(t, customerSvc)
	for i := 0; i < 3; i++ {
		_, err := policySvc.Create(context.Background(), service.CreatePolicyInput{
			CustomerID: c.ID, ProductType: "Health", SumInsured: 100000, Premium: 1000,
			StartDate: "2026-01-01", EndDate: "2026-12-31",
		})
		require.NoError(t, err)
	}

	res, err := policySvc.List(context.Background(), service.PolicyListFilterInput{Page: 1, PageSize: 2})
	require.NoError(t, err)
	require.Equal(t, 3, res.TotalItems)
	require.Equal(t, 2, res.TotalPages)
	require.Len(t, res.Items, 2)
}
