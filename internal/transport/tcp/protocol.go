package tcp

import (
	"io"

	"github.com/master/pow/internal/domain"
	"github.com/master/pow/internal/protocol"
)

type MessageType = protocol.MessageType

const (
	MessageTypeChallenge = protocol.MessageTypeChallenge
	MessageTypeSolution  = protocol.MessageTypeSolution
	MessageTypeQuote     = protocol.MessageTypeQuote
	MessageTypeError     = protocol.MessageTypeError
)

type Message = protocol.Message

func NewChallengeMessage(challenge *domain.Challenge) *Message {
	return protocol.NewChallengeMessage(challenge)
}

func NewSolutionMessage(nonce uint64) *Message {
	return protocol.NewSolutionMessage(nonce)
}

func NewQuoteMessage(quote *domain.Quote) *Message {
	return protocol.NewQuoteMessage(quote)
}

func NewErrorMessage(err error) *Message {
	return protocol.NewErrorMessage(err)
}

type Encoder = protocol.Encoder

func NewEncoder(w io.Writer) *Encoder {
	return protocol.NewEncoder(w)
}

type Decoder = protocol.Decoder

func NewDecoder(r io.Reader) *Decoder {
	return protocol.NewDecoder(r)
}
