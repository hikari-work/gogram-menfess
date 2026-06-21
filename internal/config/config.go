package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	ApiID        int
	ApiHash      string
	BotToken     string
	OwnerIDs     []int64
	MongoURI     string
	DatabaseName string
	ChannelTarget string
}

func Load() *Config {
	// Try loading .env file, ignore if not exists
	_ = godotenv.Load()

	apiIDStr := os.Getenv("API_ID")
	if apiIDStr == "" {
		log.Fatal("API_ID environment variable is required")
	}
	apiID, err := strconv.Atoi(apiIDStr)
	if err != nil {
		log.Fatalf("Invalid API_ID: %v", err)
	}

	apiHash := os.Getenv("API_HASH")
	if apiHash == "" {
		log.Fatal("API_HASH environment variable is required")
	}

	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatal("BOT_TOKEN environment variable is required")
	}

	ownersRaw := os.Getenv("OWNER_IDS")
	ownersRaw = strings.ReplaceAll(ownersRaw, ";", ",")
	var ownerIDs []int64
	for _, raw := range strings.Split(ownersRaw, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		id, err := strconv.ParseInt(raw, 10, 64)
		if err == nil {
			ownerIDs = append(ownerIDs, id)
		}
	}

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "menfes_confes"
	}

	channelTarget := os.Getenv("CHANNEL_TARGET")

	return &Config{
		ApiID:         apiID,
		ApiHash:       apiHash,
		BotToken:      botToken,
		OwnerIDs:      ownerIDs,
		MongoURI:      mongoURI,
		DatabaseName:  dbName,
		ChannelTarget: channelTarget,
	}
}
