package tcp

import (
	"net"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/master/pow/internal/application"
	"github.com/master/pow/internal/domain"
	"github.com/master/pow/internal/errs"
	"github.com/master/pow/internal/service"
)

type mockQuoteStorage struct{}

func (m *mockQuoteStorage) Random() *domain.Quote {
	return &domain.Quote{Text: "Test wisdom", Author: "Test Author"}
}

func setupTestHandler(difficulty uint8) (*Handler, net.Listener) {
	logger := zerolog.Nop()
	verifier := service.NewSHA256Verifier()
	storage := &mockQuoteStorage{}
	appService := application.NewServerAppService(difficulty, verifier, storage)
	handler := NewHandler(appService, 5*time.Second, 5*time.Second, logger)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}

	return handler, listener
}

func TestHandler_SuccessfulFlow(t *testing.T) {
	handler, listener := setupTestHandler(4)
	defer listener.Close()

	go func() {
		conn, _ := listener.Accept()
		handler.Handle(conn)
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	require.NoError(t, err)
	defer conn.Close()

	enc := NewEncoder(conn)
	dec := NewDecoder(conn)

	msg, err := dec.Decode()
	require.NoError(t, err)
	assert.Equal(t, MessageTypeChallenge, msg.Type)

	challenge := msg.ToChallenge()
	challenge.ExpiresAt = time.Now().Add(time.Minute)
	nonce, ok := service.Solve(challenge)
	require.True(t, ok)

	require.NoError(t, enc.Encode(NewSolutionMessage(nonce)))

	msg, err = dec.Decode()
	require.NoError(t, err)
	assert.Equal(t, MessageTypeQuote, msg.Type)
	assert.Equal(t, "Test wisdom", msg.Text)
}

func TestHandler_InvalidSolution(t *testing.T) {
	handler, listener := setupTestHandler(8)
	defer listener.Close()

	go func() {
		conn, _ := listener.Accept()
		handler.Handle(conn)
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	require.NoError(t, err)
	defer conn.Close()

	enc := NewEncoder(conn)
	dec := NewDecoder(conn)

	_, err = dec.Decode()
	require.NoError(t, err)

	require.NoError(t, enc.Encode(NewSolutionMessage(999999)))

	msg, err := dec.Decode()
	require.NoError(t, err)
	assert.Equal(t, MessageTypeError, msg.Type)
	assert.Contains(t, msg.Error, errs.ErrInvalidSolution.Error())
}

func TestHandler_ProtocolViolation(t *testing.T) {
	handler, listener := setupTestHandler(4)
	defer listener.Close()

	go func() {
		conn, _ := listener.Accept()
		handler.Handle(conn)
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	require.NoError(t, err)
	defer conn.Close()

	enc := NewEncoder(conn)
	dec := NewDecoder(conn)

	_, err = dec.Decode()
	require.NoError(t, err)

	require.NoError(t, enc.Encode(NewQuoteMessage(&domain.Quote{Text: "wrong", Author: "type"})))

	msg, err := dec.Decode()
	require.NoError(t, err)
	assert.Equal(t, MessageTypeError, msg.Type)
	assert.Contains(t, msg.Error, errs.ErrProtocolViolation.Error())
}
