package handler

import (
	"context"
	"time"

	"gogram-menfess/internal/config"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/tg"
	"go.uber.org/zap"
)

type commandEntry struct {
	adminOnly  bool
	exactMatch bool
	run        func(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error
}

type Handler struct {
	cfg          *config.Config
	client       *telegram.Client
	senderClient *message.Sender
	logger       *zap.Logger
	commands     map[string]commandEntry
	startTime    time.Time
}

func New(cfg *config.Config, client *telegram.Client, senderClient *message.Sender, logger *zap.Logger) *Handler {
	h := &Handler{
		cfg:          cfg,
		client:       client,
		senderClient: senderClient,
		logger:       logger,
		commands:     make(map[string]commandEntry),
		startTime:    time.Now(),
	}
	h.registerCommands()
	return h
}
