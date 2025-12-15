package domain

type Verifier interface {
	NewChallenge(difficulty uint8) (*Challenge, error)
	Verify(challenge *Challenge, nonce uint64) bool
}
