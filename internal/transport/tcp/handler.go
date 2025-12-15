package tcp

import (
	"fmt"
	"net"
	"time"

	"github.com/rs/zerolog"

	"github.com/master/pow/internal/application"
	"github.com/master/pow/internal/errs"
)

type Handler struct {
	app          *application.ServerAppService
	readTimeout  time.Duration
	writeTimeout time.Duration
	logger       zerolog.Logger
}

func NewHandler(
	app *application.ServerAppService,
	readTimeout time.Duration,
	writeTimeout time.Duration,
	logger zerolog.Logger,
) *Handler {
	return &Handler{
		app:          app,
		readTimeout:  readTimeout,
		writeTimeout: writeTimeout,
		logger:       logger,
	}
}

func (h *Handler) Handle(conn net.Conn) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	log := h.logger.With().Str("addr", remoteAddr).Logger()

	log.Info().Msg("new connection")

	enc := NewEncoder(conn)
	dec := NewDecoder(conn)

	challenge, err := h.app.CreateChallenge()
	if err != nil {
		log.Error().Err(err).Msg("failed to create challenge")
		return
	}

	if err := conn.SetWriteDeadline(time.Now().Add(h.writeTimeout)); err != nil {
		log.Error().Err(err).Msg("failed to set write deadline")
		return
	}

	if err := enc.Encode(NewChallengeMessage(challenge)); err != nil {
		log.Error().Err(err).Msg("failed to send challenge")
		return
	}

	if err := conn.SetReadDeadline(time.Now().Add(h.readTimeout)); err != nil {
		log.Error().Err(err).Msg("failed to set read deadline")
		return
	}

	msg, err := dec.Decode()
	if err != nil {
		log.Error().Err(err).Msg("failed to read solution")
		return
	}

	if msg.Type != MessageTypeSolution {
		log.Warn().Str("type", string(msg.Type)).Msg("unexpected message type")
		if err := conn.SetWriteDeadline(time.Now().Add(h.writeTimeout)); err != nil {
			log.Error().Err(err).Msg("failed to set write deadline")
			return
		}
		protocolErr := fmt.Errorf("%w: expected %s, got %s", errs.ErrProtocolViolation, MessageTypeSolution, msg.Type)
		if err := enc.Encode(NewErrorMessage(protocolErr)); err != nil {
			log.Error().Err(err).Msg("failed to send error")
		}
		return
	}

	quote, err := h.app.VerifyAndGetQuote(challenge, msg.Nonce)
	if err != nil {
		log.Warn().Err(err).Msg("verification failed")
		if err := conn.SetWriteDeadline(time.Now().Add(h.writeTimeout)); err != nil {
			log.Error().Err(err).Msg("failed to set write deadline")
			return
		}
		if err := enc.Encode(NewErrorMessage(err)); err != nil {
			log.Error().Err(err).Msg("failed to send error")
		}
		return
	}

	if err := conn.SetWriteDeadline(time.Now().Add(h.writeTimeout)); err != nil {
		log.Error().Err(err).Msg("failed to set write deadline")
		return
	}

	if err := enc.Encode(NewQuoteMessage(quote)); err != nil {
		log.Error().Err(err).Msg("failed to send quote")
		return
	}

	log.Info().Str("author", quote.Author).Msg("quote sent")
}
