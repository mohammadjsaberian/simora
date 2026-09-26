package product

import (
	"errors"
	"testing"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"simora/pkg/richerror"
)

func TestCreateErrorClassification(t *testing.T) {
	require.True(t, richerror.IsInvalid(classifyCreateError(&pq.Error{Code: "23503"})))
	require.True(t, richerror.IsInvalid(classifyCreateError(&pq.Error{Code: "23514"})))
	require.True(t, richerror.IsConflict(classifyCreateError(&pq.Error{Code: "23505"})))
	require.True(t, richerror.IsUnexpected(classifyCreateError(errors.New("connection failed"))))
}
