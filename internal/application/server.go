package application

import (
	"fmt"

	"github.com/master/pow/internal/domain"
	"github.com/master/pow/internal/errs"
)

type ServerAppService struct {
	difficulty   uint8
	verifier     domain.Verifier
	quoteStorage domain.QuoteStorage
}

func NewServerAppService(
	difficulty uint8,
	verifier domain.Verifier,
	quoteStorage domain.QuoteStorage,
) *ServerAppService {
	return &ServerAppService{
		difficulty:   difficulty,
		verifier:     verifier,
		quoteStorage: quoteStorage,
	}
}

func (s *ServerAppService) CreateChallenge() (*domain.Challenge, error) {
	return s.verifier.NewChallenge(s.difficulty)
}

func (s *ServerAppService) VerifyAndGetQuote(challenge *domain.Challenge, nonce uint64) (*domain.Quote, error) {
	if challenge.IsExpired() {
		return nil, fmt.Errorf("%w: rand=%s", errs.ErrChallengeExpired, challenge.Rand)
	}

	if !s.verifier.Verify(challenge, nonce) {
		return nil, fmt.Errorf("%w: nonce=%d", errs.ErrInvalidSolution, nonce)
	}

	return s.quoteStorage.Random(), nil
}
