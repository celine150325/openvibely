package coach

import (
	"context"
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestSendMessage(t *testing.T) {
	s := NewService(nil)
	msg, err := s.SendMessage(context.Background(), "u1", "hello")
	assert.NoError(t, err)
	assert.Equal(t, "assistant", msg.Role)
}
