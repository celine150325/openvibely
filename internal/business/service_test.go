package business

import (
	"context"
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestGetSummary(t *testing.T) {
	s := NewService(nil)
	sum, err := s.GetSummary(context.Background(), "u1")
	assert.NoError(t, err)
	assert.Equal(t, float64(600), sum.NetProfit)
}
