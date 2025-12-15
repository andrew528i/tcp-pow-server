package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/master/pow/internal/domain"
)

func TestSHA256Verifier_NewChallenge(t *testing.T) {
	v := NewSHA256Verifier()

	challenge, err := v.NewChallenge(20)
	require.NoError(t, err)

	assert.NotEmpty(t, challenge.Rand)
	assert.Len(t, challenge.Rand, 32)
	assert.Equal(t, uint8(20), challenge.Difficulty)
	assert.True(t, challenge.ExpiresAt.After(time.Now()))
}

func TestSHA256Verifier_Verify(t *testing.T) {
	v := NewSHA256Verifier()

	challenge := &domain.Challenge{
		Rand:       "test",
		Difficulty: 8,
		ExpiresAt:  time.Now().Add(time.Minute),
	}

	nonce, ok := Solve(challenge)
	require.True(t, ok)

	assert.True(t, v.Verify(challenge, nonce))
	assert.False(t, v.Verify(challenge, nonce+1))
}

func TestSHA256Verifier_VerifyExpired(t *testing.T) {
	v := NewSHA256Verifier()

	challenge := &domain.Challenge{
		Rand:       "test",
		Difficulty: 4,
		ExpiresAt:  time.Now().Add(-time.Second),
	}

	assert.False(t, v.Verify(challenge, 0))
}

func TestHasLeadingZeroBits(t *testing.T) {
	tests := []struct {
		hash     []byte
		bits     uint8
		expected bool
	}{
		{[]byte{0x00, 0x00, 0xFF}, 16, true},
		{[]byte{0x00, 0x00, 0xFF}, 17, false},
		{[]byte{0x00, 0x0F, 0xFF}, 12, true},
		{[]byte{0x00, 0x0F, 0xFF}, 13, false},
		{[]byte{0x00, 0x00, 0x00}, 24, true},
		{[]byte{0x01, 0x00, 0x00}, 8, false},
		{[]byte{0x00, 0x00, 0x00}, 0, true},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.expected, hasLeadingZeroBits(tt.hash, tt.bits))
	}
}

func TestSolve(t *testing.T) {
	challenge := &domain.Challenge{
		Rand:       "test123",
		Difficulty: 12,
		ExpiresAt:  time.Now().Add(time.Minute),
	}

	nonce, ok := Solve(challenge)
	require.True(t, ok)

	v := NewSHA256Verifier()
	assert.True(t, v.Verify(challenge, nonce))
}
