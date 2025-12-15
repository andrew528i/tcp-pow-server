package application

import (
	"fmt"
	"net"
	"time"

	"github.com/master/pow/internal/domain"
	"github.com/master/pow/internal/errs"
	"github.com/master/pow/internal/protocol"
	"github.com/master/pow/internal/service"
)

type ClientAppService struct {
	serverAddr     string
	connectTimeout time.Duration
	readTimeout    time.Duration
	writeTimeout   time.Duration
	solveTimeout   time.Duration
}

func NewClientAppService(
	serverAddr string,
	connectTimeout time.Duration,
	readTimeout time.Duration,
	writeTimeout time.Duration,
	solveTimeout time.Duration,
) *ClientAppService {
	return &ClientAppService{
		serverAddr:     serverAddr,
		connectTimeout: connectTimeout,
		readTimeout:    readTimeout,
		writeTimeout:   writeTimeout,
		solveTimeout:   solveTimeout,
	}
}

type QuoteResult struct {
	Quote   *domain.Quote
	Nonce   uint64
	Elapsed time.Duration
}

func (c *ClientAppService) GetQuote() (*QuoteResult, error) {
	conn, err := net.DialTimeout("tcp", c.serverAddr, c.connectTimeout)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", c.serverAddr, err)
	}
	defer conn.Close()

	enc := protocol.NewEncoder(conn)
	dec := protocol.NewDecoder(conn)

	challenge, err := c.receiveChallenge(conn, dec)
	if err != nil {
		return nil, err
	}

	startTime := time.Now()
	nonce, ok := service.Solve(challenge)
	if !ok {
		return nil, errs.ErrSolveTimeout
	}
	elapsed := time.Since(startTime)

	quote, err := c.sendSolutionAndReceiveQuote(conn, enc, dec, nonce)
	if err != nil {
		return nil, err
	}

	return &QuoteResult{
		Quote:   quote,
		Nonce:   nonce,
		Elapsed: elapsed,
	}, nil
}

func (c *ClientAppService) receiveChallenge(conn net.Conn, dec *protocol.Decoder) (*domain.Challenge, error) {
	if err := conn.SetReadDeadline(time.Now().Add(c.readTimeout)); err != nil {
		return nil, fmt.Errorf("set read deadline: %w", err)
	}

	msg, err := dec.Decode()
	if err != nil {
		return nil, fmt.Errorf("receive challenge: %w", err)
	}

	if msg.Type != protocol.MessageTypeChallenge {
		return nil, fmt.Errorf("%w: expected %s, got %s", errs.ErrUnexpectedMessage, protocol.MessageTypeChallenge, msg.Type)
	}

	challenge := msg.ToChallenge()
	challenge.ExpiresAt = time.Now().Add(c.solveTimeout)

	return challenge, nil
}

func (c *ClientAppService) sendSolutionAndReceiveQuote(conn net.Conn, enc *protocol.Encoder, dec *protocol.Decoder, nonce uint64) (*domain.Quote, error) {
	if err := conn.SetWriteDeadline(time.Now().Add(c.writeTimeout)); err != nil {
		return nil, fmt.Errorf("set write deadline: %w", err)
	}

	if err := enc.Encode(protocol.NewSolutionMessage(nonce)); err != nil {
		return nil, fmt.Errorf("send solution: %w", err)
	}

	if err := conn.SetReadDeadline(time.Now().Add(c.readTimeout)); err != nil {
		return nil, fmt.Errorf("set read deadline: %w", err)
	}

	msg, err := dec.Decode()
	if err != nil {
		return nil, fmt.Errorf("receive response: %w", err)
	}

	switch msg.Type {
	case protocol.MessageTypeQuote:
		return msg.ToQuote(), nil
	case protocol.MessageTypeError:
		return nil, fmt.Errorf("server error: %s", msg.Error)
	default:
		return nil, fmt.Errorf("%w: expected %s, got %s", errs.ErrUnexpectedMessage, protocol.MessageTypeQuote, msg.Type)
	}
}
