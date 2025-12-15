package application

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/master/pow/internal/domain"
	"github.com/master/pow/internal/errs"
)

type mockVerifier struct {
	challenge    *domain.Challenge
	challengeErr error
	verifyResult bool
}

func (m *mockVerifier) NewChallenge(difficulty uint8) (*domain.Challenge, error) {
	if m.challengeErr != nil {
		return nil, m.challengeErr
	}
	if m.challenge != nil {
		return m.challenge, nil
	}
	return &domain.Challenge{
		Rand:       "mock-rand",
		Difficulty: difficulty,
		ExpiresAt:  time.Now().Add(time.Minute),
	}, nil
}

func (m *mockVerifier) Verify(_ *domain.Challenge, _ uint64) bool {
	return m.verifyResult
}

type mockQuoteStorage struct {
	quote *domain.Quote
}

func (m *mockQuoteStorage) Random() *domain.Quote {
	if m.quote != nil {
		return m.quote
	}
	return &domain.Quote{Text: "Test quote", Author: "Test Author"}
}

func TestServerAppService_CreateChallenge(t *testing.T) {
	verifier := &mockVerifier{}
	storage := &mockQuoteStorage{}
	service := NewServerAppService(20, verifier, storage)

	challenge, err := service.CreateChallenge()

	require.NoError(t, err)
	assert.Equal(t, "mock-rand", challenge.Rand)
	assert.Equal(t, uint8(20), challenge.Difficulty)
}

func TestServerAppService_VerifyAndGetQuote(t *testing.T) {
	tests := []struct {
		name         string
		challenge    *domain.Challenge
		verifyResult bool
		expectedErr  error
	}{
		{
			name: "successful verification",
			challenge: &domain.Challenge{
				Rand:       "test",
				Difficulty: 10,
				ExpiresAt:  time.Now().Add(time.Minute),
			},
			verifyResult: true,
			expectedErr:  nil,
		},
		{
			name: "expired challenge",
			challenge: &domain.Challenge{
				Rand:       "test",
				Difficulty: 10,
				ExpiresAt:  time.Now().Add(-time.Second),
			},
			verifyResult: true,
			expectedErr:  errs.ErrChallengeExpired,
		},
		{
			name: "invalid solution",
			challenge: &domain.Challenge{
				Rand:       "test",
				Difficulty: 10,
				ExpiresAt:  time.Now().Add(time.Minute),
			},
			verifyResult: false,
			expectedErr:  errs.ErrInvalidSolution,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifier := &mockVerifier{verifyResult: tt.verifyResult}
			storage := &mockQuoteStorage{}
			service := NewServerAppService(10, verifier, storage)

			quote, err := service.VerifyAndGetQuote(tt.challenge, 12345)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				assert.Nil(t, quote)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, quote)
				assert.Equal(t, "Test quote", quote.Text)
				assert.Equal(t, "Test Author", quote.Author)
			}
		})
	}
}
