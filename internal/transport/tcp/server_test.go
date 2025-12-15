package tcp

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/master/pow/internal/application"
	"github.com/master/pow/internal/service"
)

func TestServer_StartAndShutdown(t *testing.T) {
	logger := zerolog.Nop()
	verifier := service.NewSHA256Verifier()
	storage := &mockQuoteStorage{}
	appService := application.NewServerAppService(4, verifier, storage)
	handler := NewHandler(appService, 5*time.Second, 5*time.Second, logger)

	server := NewServer("127.0.0.1:0", handler, logger)

	ctx, cancel := context.WithCancel(context.Background())

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.Start(ctx)
	}()

	time.Sleep(50 * time.Millisecond)

	conn, err := net.Dial("tcp", server.listener.Addr().String())
	require.NoError(t, err)
	conn.Close()

	cancel()

	select {
	case err := <-serverErr:
		assert.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("server did not shut down")
	}
}

func TestServer_InvalidAddress(t *testing.T) {
	logger := zerolog.Nop()
	verifier := service.NewSHA256Verifier()
	storage := &mockQuoteStorage{}
	appService := application.NewServerAppService(4, verifier, storage)
	handler := NewHandler(appService, 5*time.Second, 5*time.Second, logger)

	server := NewServer("invalid:address:99999", handler, logger)

	ctx := context.Background()
	err := server.Start(ctx)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "listen")
}
