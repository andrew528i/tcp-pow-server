package bootstrap

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"

	"github.com/master/pow/internal/application"
	"github.com/master/pow/internal/config"
	"github.com/master/pow/internal/domain"
	"github.com/master/pow/internal/repository"
	"github.com/master/pow/internal/service"
	"github.com/master/pow/internal/transport/tcp"
)

type ServerApplication struct {
	Ctx    context.Context
	Cancel context.CancelFunc

	Config *config.ServerConfig
	Logger zerolog.Logger

	Verifier     domain.Verifier
	QuoteStorage domain.QuoteStorage

	AppService *application.ServerAppService
	Handler    *tcp.Handler
	Server     *tcp.Server
}

func NewServerApplication() *ServerApplication {
	return &ServerApplication{}
}

func (s *ServerApplication) Initialize() error {
	s.Ctx, s.Cancel = signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	s.Logger = zerolog.New(zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
	}).With().Timestamp().Logger()

	s.Config = config.LoadServerConfig()
	if err := s.Config.Validate(); err != nil {
		return err
	}

	s.Logger.Info().
		Str("addr", s.Config.Addr).
		Uint8("difficulty", s.Config.Difficulty).
		Dur("read_timeout", s.Config.ReadTimeout).
		Dur("write_timeout", s.Config.WriteTimeout).
		Msg("configuration loaded")

	s.Verifier = service.NewSHA256Verifier()
	s.QuoteStorage = repository.NewInMemoryQuoteStorage()

	s.AppService = application.NewServerAppService(
		s.Config.Difficulty,
		s.Verifier,
		s.QuoteStorage,
	)

	s.Handler = tcp.NewHandler(
		s.AppService,
		s.Config.ReadTimeout,
		s.Config.WriteTimeout,
		s.Logger,
	)

	s.Server = tcp.NewServer(s.Config.Addr, s.Handler, s.Logger)

	s.Logger.Info().Msg("application initialized")

	return nil
}

func (s *ServerApplication) Start() error {
	s.Logger.Info().Msg("application starting")

	err := s.Server.Start(s.Ctx)

	level := zerolog.InfoLevel
	if err != nil {
		level = zerolog.ErrorLevel
	}

	s.Logger.WithLevel(level).Err(err).Msg("application stopped")

	return err
}
