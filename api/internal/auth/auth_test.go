package auth

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword("correct horse")
	require.NoError(t, err)
	require.True(t, CheckPassword(h, "correct horse"))
	require.False(t, CheckPassword(h, "wrong"))
}

func TestNewToken(t *testing.T) {
	a, ah := NewToken()
	b, _ := NewToken()
	require.NotEqual(t, a, b)
	require.Len(t, ah, 64)
	require.Equal(t, ah, HashToken(a))
}
