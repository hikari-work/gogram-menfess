package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"pesanbot/internal/config"
	"pesanbot/internal/db"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

func main() {
	// Setup context that will be cancelled on SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("Starting 🤫 Pesanbot (gotd version)...")

	// 1. Load Configurations
	cfg := config.Load()
	log.Println("Configuration loaded.")

	// 2. Initialize Database Connection
	db.Init(ctx, cfg)
	log.Printf("MongoDB ready (db: %s)", cfg.DatabaseName)

	// 3. Initialize gotd MTProto Dispatcher
	dispatcher := tg.NewUpdateDispatcher()

	// Handle updates here as needed
	dispatcher.OnNewMessage(func(ctx context.Context, e tg.Entities, u *tg.UpdateNewMessage) error {
		msg, ok := u.Message.(*tg.Message)
		if !ok {
			return nil
		}
		log.Printf("Received message from ID %d: %s", msg.PeerID, msg.Message)
		return nil
	})

	// 4. Create and run the gotd Telegram MTProto Client
	client := telegram.NewClient(cfg.ApiID, cfg.ApiHash, telegram.Options{
		UpdateHandler: dispatcher,
	})

	err := client.Run(ctx, func(ctx context.Context) error {
		// 5. Authorize as a Bot
		status, err := client.Auth().Bot(ctx, cfg.BotToken)
		if err != nil {
			return err
		}

		botUser, ok := status.User.(*tg.User)
		if ok {
			log.Printf("Bot successfully active: @%s", botUser.Username)
		} else {
			log.Println("Bot successfully active.")
		}

		log.Println("🤫 Pesanbot is ready to serve.")

		// Keep connection alive until context is cancelled
		<-ctx.Done()
		log.Println("Shutting down bot client...")
		return nil
	})

	if err != nil && err != context.Canceled {
		log.Fatalf("Fatal error running bot: %v", err)
	}

	log.Println("Pesanbot stopped successfully.")
}
