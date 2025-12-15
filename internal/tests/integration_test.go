package tests

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/master/pow/internal/application"
	"github.com/master/pow/internal/errs"
	"github.com/master/pow/internal/repository"
	"github.com/master/pow/internal/service"
	"github.com/master/pow/internal/transport/tcp"
)

func TestIntegration_FullFlow(t *testing.T) {
	logger := zerolog.Nop()

	verifier := service.NewSHA256Verifier()
	quoteStorage := repository.NewInMemoryQuoteStorage()
	appService := application.NewServerAppService(8, verifier, quoteStorage)
	handler := tcp.NewHandler(appService, 30*time.Second, 10*time.Second, logger)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	serverAddr := listener.Addr().String()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
					continue
				}
			}
			go handler.Handle(conn)
		}
	}()

	conn, err := net.DialTimeout("tcp", serverAddr, 5*time.Second)
	require.NoError(t, err)
	defer conn.Close()

	enc := tcp.NewEncoder(conn)
	dec := tcp.NewDecoder(conn)

	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))

	msg, err := dec.Decode()
	require.NoError(t, err)
	require.Equal(t, tcp.MessageTypeChallenge, msg.Type)
	assert.Equal(t, uint8(8), msg.Difficulty)

	challenge := msg.ToChallenge()
	challenge.ExpiresAt = time.Now().Add(30 * time.Second)

	nonce, ok := service.Solve(challenge)
	require.True(t, ok)

	require.NoError(t, conn.SetWriteDeadline(time.Now().Add(5*time.Second)))
	require.NoError(t, enc.Encode(tcp.NewSolutionMessage(nonce)))
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))

	msg, err = dec.Decode()
	require.NoError(t, err)
	require.Equal(t, tcp.MessageTypeQuote, msg.Type)
	assert.NotEmpty(t, msg.Text)
	assert.NotEmpty(t, msg.Author)

	t.Logf("received quote: \"%s\" — %s", msg.Text, msg.Author)
}

func TestIntegration_InvalidSolution(t *testing.T) {
	logger := zerolog.Nop()

	verifier := service.NewSHA256Verifier()
	quoteStorage := repository.NewInMemoryQuoteStorage()
	appService := application.NewServerAppService(8, verifier, quoteStorage)
	handler := tcp.NewHandler(appService, 30*time.Second, 10*time.Second, logger)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	serverAddr := listener.Addr().String()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
					continue
				}
			}
			go handler.Handle(conn)
		}
	}()

	conn, err := net.DialTimeout("tcp", serverAddr, 5*time.Second)
	require.NoError(t, err)
	defer conn.Close()

	enc := tcp.NewEncoder(conn)
	dec := tcp.NewDecoder(conn)

	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))

	msg, err := dec.Decode()
	require.NoError(t, err)
	require.Equal(t, tcp.MessageTypeChallenge, msg.Type)

	require.NoError(t, conn.SetWriteDeadline(time.Now().Add(5*time.Second)))
	require.NoError(t, enc.Encode(tcp.NewSolutionMessage(12345)))
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))

	msg, err = dec.Decode()
	require.NoError(t, err)
	require.Equal(t, tcp.MessageTypeError, msg.Type)
	assert.Contains(t, msg.Error, errs.ErrInvalidSolution.Error())
}

func TestIntegration_MultipleClients(t *testing.T) {
	logger := zerolog.Nop()

	verifier := service.NewSHA256Verifier()
	quoteStorage := repository.NewInMemoryQuoteStorage()
	appService := application.NewServerAppService(4, verifier, quoteStorage)
	handler := tcp.NewHandler(appService, 30*time.Second, 10*time.Second, logger)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	serverAddr := listener.Addr().String()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return
				default:
					continue
				}
			}
			go handler.Handle(conn)
		}
	}()

	clientCount := 5
	results := make(chan error, clientCount)

	for i := 0; i < clientCount; i++ {
		go func() {
			results <- runClient(serverAddr)
		}()
	}

	for i := 0; i < clientCount; i++ {
		err := <-results
		assert.NoError(t, err, "client %d failed", i)
	}
}

func runClient(serverAddr string) error {
	conn, err := net.DialTimeout("tcp", serverAddr, 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()

	enc := tcp.NewEncoder(conn)
	dec := tcp.NewDecoder(conn)

	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}

	msg, err := dec.Decode()
	if err != nil {
		return err
	}

	if msg.Type != tcp.MessageTypeChallenge {
		return err
	}

	challenge := msg.ToChallenge()
	challenge.ExpiresAt = time.Now().Add(30 * time.Second)

	nonce, ok := service.Solve(challenge)
	if !ok {
		return err
	}

	if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}

	if err := enc.Encode(tcp.NewSolutionMessage(nonce)); err != nil {
		return err
	}

	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}

	msg, err = dec.Decode()
	if err != nil {
		return err
	}

	if msg.Type != tcp.MessageTypeQuote {
		return err
	}

	return nil
}
