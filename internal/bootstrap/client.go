package bootstrap

import (
	"os"
	"time"

	"github.com/rs/zerolog"

	"github.com/master/pow/internal/application"
	"github.com/master/pow/internal/config"
)

type ClientApplication struct {
	Config     *config.ClientConfig
	Logger     zerolog.Logger
	AppService *application.ClientAppService
}

func NewClientApplication() *ClientApplication {
	return &ClientApplication{}
}

func (c *ClientApplication) Initialize() error {
	c.Logger = zerolog.New(zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
	}).With().Timestamp().Logger()

	c.Config = config.LoadClientConfig()
	if err := c.Config.Validate(); err != nil {
		return err
	}

	c.AppService = application.NewClientAppService(
		c.Config.ServerAddr,
		c.Config.ConnectTimeout,
		c.Config.ReadTimeout,
		c.Config.WriteTimeout,
		c.Config.SolveTimeout,
	)

	c.Logger.Info().Msg("client initialized")

	return nil
}

func (c *ClientApplication) Run() error {
	c.Logger.Info().Str("addr", c.Config.ServerAddr).Msg("connecting to server")

	result, err := c.AppService.GetQuote()
	if err != nil {
		return err
	}

	c.Logger.Info().
		Uint64("nonce", result.Nonce).
		Dur("elapsed", result.Elapsed).
		Msg("solution found")

	c.Logger.Info().
		Str("text", result.Quote.Text).
		Str("author", result.Quote.Author).
		Msg("word of wisdom received")

	return nil
}
