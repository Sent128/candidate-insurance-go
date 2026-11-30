package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/Sent128/candidate-insurance-go.git/internal/core/service"
		"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/out/persistence/memory"
	"github.com/stretchr/testify/require"
)

type fixedClock struct{ t time.Time }

func (f fixedClock) Now() time.Time { return f.t }

func TestCustomerService_Create_InvalidNationalID(t *testing.T) {
	clock := fixedClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	svc := service.NewCustomerService(memory.NewCustomerRepository(clock), memory.NewPolicyRepository(clock), clock)

	_, err := svc.Create(context.Background(), service.CreateCustomerInput{
		NationalID:  "123", // invalid
		FirstName:   "John",
		LastName:    "Doe",
		DateOfBirth: "1990-01-01",
		Email:       "john@example.com",
	})

	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrorKindValidation, appErr.Kind)
	require.Contains(t, appErr.Errors, "nationalId")
}

func TestCustomerService_Create_Duplicate_ReturnsConflict(t *testing.T) {
	clock := fixedClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	svc := service.NewCustomerService(memory.NewCustomerRepository(clock), memory.NewPolicyRepository(clock), clock)
	req := service.CreateCustomerInput{
		NationalID:  "1234567890121", // checksum valid
		FirstName:   "John",
		LastName:    "Doe",
		DateOfBirth: "1990-01-01",
		Email:       "john@example.com",
	}

	_, err := svc.Create(context.Background(), req)
	require.NoError(t, err)

	_, err = svc.Create(context.Background(), req)
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, domain.ErrorKindConflict, appErr.Kind)
}
