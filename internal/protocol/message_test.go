package protocol

import (
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/master/pow/internal/domain"
	"github.com/master/pow/internal/errs"
)

func TestEncoderDecoder(t *testing.T) {
	challenge := &domain.Challenge{
		Rand:       "abc123",
		Difficulty: 20,
		ExpiresAt:  time.Now().Add(time.Minute),
	}

	buf := &bytes.Buffer{}
	enc := NewEncoder(buf)
	require.NoError(t, enc.Encode(NewChallengeMessage(challenge)))

	dec := NewDecoder(buf)
	msg, err := dec.Decode()
	require.NoError(t, err)

	assert.Equal(t, MessageTypeChallenge, msg.Type)
	assert.Equal(t, challenge.Rand, msg.Rand)
	assert.Equal(t, challenge.Difficulty, msg.Difficulty)
}

func TestSolutionMessage(t *testing.T) {
	buf := &bytes.Buffer{}
	enc := NewEncoder(buf)
	require.NoError(t, enc.Encode(NewSolutionMessage(12345678)))

	dec := NewDecoder(buf)
	msg, err := dec.Decode()
	require.NoError(t, err)

	assert.Equal(t, MessageTypeSolution, msg.Type)
	assert.Equal(t, uint64(12345678), msg.Nonce)
}

func TestQuoteMessage(t *testing.T) {
	quote := &domain.Quote{
		Text:   "Test quote",
		Author: "Test Author",
	}

	buf := &bytes.Buffer{}
	enc := NewEncoder(buf)
	require.NoError(t, enc.Encode(NewQuoteMessage(quote)))

	dec := NewDecoder(buf)
	msg, err := dec.Decode()
	require.NoError(t, err)

	assert.Equal(t, MessageTypeQuote, msg.Type)
	assert.Equal(t, quote.Text, msg.Text)
	assert.Equal(t, quote.Author, msg.Author)
}

func TestErrorMessage(t *testing.T) {
	buf := &bytes.Buffer{}
	enc := NewEncoder(buf)
	require.NoError(t, enc.Encode(NewErrorMessage(errs.ErrInvalidSolution)))

	dec := NewDecoder(buf)
	msg, err := dec.Decode()
	require.NoError(t, err)

	assert.Equal(t, MessageTypeError, msg.Type)
	assert.Equal(t, errs.ErrInvalidSolution.Error(), msg.Error)
}

func TestDecoderEOF(t *testing.T) {
	buf := &bytes.Buffer{}
	dec := NewDecoder(buf)

	_, err := dec.Decode()
	assert.ErrorIs(t, err, io.EOF)
}

func TestToChallenge(t *testing.T) {
	msg := &Message{
		Type:       MessageTypeChallenge,
		Rand:       "test123",
		Difficulty: 16,
	}

	challenge := msg.ToChallenge()

	assert.Equal(t, msg.Rand, challenge.Rand)
	assert.Equal(t, msg.Difficulty, challenge.Difficulty)
}

func TestToQuote(t *testing.T) {
	msg := &Message{
		Type:   MessageTypeQuote,
		Text:   "Wisdom text",
		Author: "Wise Author",
	}

	quote := msg.ToQuote()

	assert.Equal(t, msg.Text, quote.Text)
	assert.Equal(t, msg.Author, quote.Author)
}
