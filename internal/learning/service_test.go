package learning

import (
	"context"
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestGetModules(t *testing.T) {
	s := NewService(nil)
	mods, err := s.GetModules(context.Background())
	assert.NoError(t, err)
	assert.NotEmpty(t, mods)
}
