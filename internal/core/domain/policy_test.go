package domain_test

import (
	"testing"
	"time"

	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/stretchr/testify/require"
)

func TestCanTransitionPolicy(t *testing.T) {
	tests := []struct {
		from, to domain.PolicyStatus
		want     bool
	}{
		{domain.PolicyStatusDraft, domain.PolicyStatusActive, true},
		{domain.PolicyStatusDraft, domain.PolicyStatusCancelled, true},
		{domain.PolicyStatusActive, domain.PolicyStatusCancelled, true},
		{domain.PolicyStatusActive, domain.PolicyStatusExpired, true},
		{domain.PolicyStatusDraft, domain.PolicyStatusExpired, false},
		{domain.PolicyStatusCancelled, domain.PolicyStatusActive, false},
		{domain.PolicyStatusExpired, domain.PolicyStatusActive, false},
		{domain.PolicyStatusActive, domain.PolicyStatusDraft, false},
	}
	for _, tt := range tests {
		require.Equal(t, tt.want, domain.CanTransitionPolicy(tt.from, tt.to), "%s->%s", tt.from, tt.to)
	}
}

func TestAgeAt(t *testing.T) {
	require.Equal(t, 25, domain.AgeAt(time.Date(2000, 6, 15, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 14, 0, 0, 0, 0, time.UTC)))
	require.Equal(t, 26, domain.AgeAt(time.Date(2000, 6, 15, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)))
	require.Equal(t, 25, domain.AgeAt(time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC), time.Date(2025, 2, 28, 0, 0, 0, 0, time.UTC)))
}
