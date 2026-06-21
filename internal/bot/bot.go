package bot

import (
	"context"
	"log"

	"gogram-menfess/internal/bot/handler"
	"gogram-menfess/internal/config"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/tg"
	"go.uber.org/zap"
)

type Bot struct {
	cfg          *config.Config
	client       *telegram.Client
	senderClient *message.Sender
	logger       *zap.Logger
	handler      *handler.Handler
}

func New(cfg *config.Config) *Bot {
	zapCfg := zap.NewDevelopmentConfig()
	zapCfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	logger, zapErr := zapCfg.Build()
	if zapErr != nil {
		log.Fatalf("Failed to initialize zap logger: %v", zapErr)
	}

	sessionStorage := &session.FileStorage{
		Path: "session.json",
	}

	dispatcher := tg.NewUpdateDispatcher()

	client := telegram.NewClient(cfg.ApiID, cfg.ApiHash, telegram.Options{
		Logger:         logger,
		SessionStorage: sessionStorage,
		UpdateHandler:  dispatcher,
	})

	senderClient := message.NewSender(client.API())

	h := handler.New(cfg, client, senderClient, logger)

	b := &Bot{
		cfg:          cfg,
		client:       client,
		senderClient: senderClient,
		logger:       logger,
		handler:      h,
	}

	// Register event handlers
	dispatcher.OnNewMessage(func(ctx context.Context, e tg.Entities, u *tg.UpdateNewMessage) error {
		return h.HandleNewMessage(ctx, e, u.Message)
	})

	dispatcher.OnNewChannelMessage(func(ctx context.Context, e tg.Entities, u *tg.UpdateNewChannelMessage) error {
		return h.HandleNewMessage(ctx, e, u.Message)
	})

	dispatcher.OnBotCallbackQuery(func(ctx context.Context, e tg.Entities, u *tg.UpdateBotCallbackQuery) error {
		return h.HandleBotCallbackQuery(ctx, e, u)
	})

	return b
}

func (b *Bot) Run(ctx context.Context) error {
	// Start daily scheduler in a background goroutine
	go b.startDailyPointsScheduler(ctx)

	return b.client.Run(ctx, func(ctx context.Context) error {
		status, err := b.client.Auth().Status(ctx)
		if err != nil {
			return err
		}

		var botUser *tg.User
		if !status.Authorized {
			log.Println("Session not authorized. Logging in as bot...")
			authStatus, err := b.client.Auth().Bot(ctx, b.cfg.BotToken)
			if err != nil {
				return err
			}
			if u, ok := authStatus.User.(*tg.User); ok {
				botUser = u
			}
		} else {
			log.Println("Session successfully restored from storage.")
			botUser = status.User
		}

		if botUser != nil {
			log.Printf("Bot successfully active: @%s", botUser.Username)
		} else {
			log.Println("Bot successfully active.")
		}

		log.Println("🤫 GoGram Menfess is ready to serve.")

		<-ctx.Done()
		log.Println("Shutting down bot client...")
		return nil
	})
}
