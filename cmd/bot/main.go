package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gogram-menfess/internal/bot"
	"gogram-menfess/internal/config"
	"gogram-menfess/internal/db"
)

func main() {
	// Setup context that will be canceled on SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("Starting 🤫 GoGram Menfess (gotd version)...")

	// 1. Load Configurations
	cfg := config.Load()
	log.Println("Configuration loaded.")

	// 2. Initialize Database Connection
	db.Init(ctx, cfg)
	log.Printf("MongoDB ready (db: %s)", cfg.DatabaseName)

	// 3. Create and run the Bot application
	botApp := bot.New(cfg)

	log.Println("Running bot dispatcher...")
	if err := botApp.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("Fatal error running bot: %v", err)
	}

	log.Println("GoGram Menfess stopped successfully.")
}
