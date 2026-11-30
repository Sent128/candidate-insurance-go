package domain_test

import (
	"errors"
	"testing"

	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/stretchr/testify/require"
)

func TestAppErrorHelpers(t *testing.T) {
	v := domain.Validation("bad", map[string][]string{"f": {"m"}})
	require.Equal(t, domain.ErrorKindValidation, v.Kind)
	require.Equal(t, "m", v.Errors["f"][0])

	n := domain.NotFound("missing")
	require.Equal(t, domain.ErrorKindNotFound, n.Kind)

	c := domain.Conflict("conflict", nil)
	require.Equal(t, domain.ErrorKindConflict, c.Kind)

	inner := errors.New("boom")
	i := domain.Internal("oops", inner)
	require.Equal(t, domain.ErrorKindInternal, i.Kind)
	require.ErrorIs(t, i, inner)
}
