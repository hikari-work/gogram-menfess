package db

import (
	"context"
	"log"

	"gogram-menfess/internal/config"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	Client   *mongo.Client
	Database *mongo.Database

	// Collections
	Users         *mongo.Collection
	States        *mongo.Collection
	Screens       *mongo.Collection
	Drafts        *mongo.Collection
	Posts         *mongo.Collection
	Confessions   *mongo.Collection
	Targets       *mongo.Collection
	Threads       *mongo.Collection
	Words         *mongo.Collection
	Hashtags      *mongo.Collection
	Vouchers      *mongo.Collection
	VoucherClaims *mongo.Collection
	Ledger        *mongo.Collection
	Audit         *mongo.Collection
	Reports       *mongo.Collection
	Locks         *mongo.Collection
	SettingsCol   *mongo.Collection
	Admins        *mongo.Collection
	Blocks        *mongo.Collection
	Broadcasts    *mongo.Collection
)

func Init(ctx context.Context, cfg *config.Config) {
	clientOpts := options.Client().ApplyURI(cfg.MongoURI)
	var err error
	Client, err = mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	err = Client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}

	Database = Client.Database(cfg.DatabaseName)

	Users = Database.Collection("users")
	States = Database.Collection("states")
	Screens = Database.Collection("screens")
	Drafts = Database.Collection("drafts")
	Posts = Database.Collection("posts")
	Confessions = Database.Collection("confessions")
	Targets = Database.Collection("targets")
	Threads = Database.Collection("threads")
	Words = Database.Collection("words")
	Hashtags = Database.Collection("hashtags")
	Vouchers = Database.Collection("vouchers")
	VoucherClaims = Database.Collection("voucher_claims")
	Ledger = Database.Collection("ledger")
	Audit = Database.Collection("audit")
	Reports = Database.Collection("reports")
	Locks = Database.Collection("locks")
	SettingsCol = Database.Collection("settings")
	Admins = Database.Collection("admins")
	Blocks = Database.Collection("blocks")
	Broadcasts = Database.Collection("broadcasts")

	createIndexes(ctx)
}

func createIndexes(ctx context.Context) {
	// Create unique / TTL indexes
	createIndex(ctx, Locks, mongo.IndexModel{
		Keys:    bson.D{{Key: "exp", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0),
	})

	createIndex(ctx, Drafts, mongo.IndexModel{
		Keys:    bson.D{{Key: "expire_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0),
	})

	createIndex(ctx, Drafts, mongo.IndexModel{
		Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "status", Value: 1}},
	})

	createIndex(ctx, Ledger, mongo.IndexModel{
		Keys:    bson.D{{Key: "ref", Value: 1}},
		Options: options.Index().SetUnique(true).SetSparse(true),
	})

	createIndex(ctx, Ledger, mongo.IndexModel{
		Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "at", Value: -1}},
	})

	createIndex(ctx, VoucherClaims, mongo.IndexModel{
		Keys:    bson.D{{Key: "code", Value: 1}, {Key: "user_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	})

	createIndex(ctx, Blocks, mongo.IndexModel{
		Keys:    bson.D{{Key: "target_id", Value: 1}, {Key: "sender_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	})

	createIndex(ctx, Confessions, mongo.IndexModel{
		Keys: bson.D{{Key: "target_id", Value: 1}, {Key: "status", Value: 1}},
	})

	createIndex(ctx, Confessions, mongo.IndexModel{
		Keys: bson.D{{Key: "sender_id", Value: 1}, {Key: "created_at", Value: -1}},
	})

	createIndex(ctx, Words, mongo.IndexModel{
		Keys:    bson.D{{Key: "w", Value: 1}},
		Options: options.Index().SetUnique(true),
	})

	createIndex(ctx, Hashtags, mongo.IndexModel{
		Keys:    bson.D{{Key: "tag", Value: 1}},
		Options: options.Index().SetUnique(true),
	})

	createIndex(ctx, Posts, mongo.IndexModel{
		Keys: bson.D{{Key: "created_at", Value: -1}},
	})

	createIndex(ctx, Audit, mongo.IndexModel{
		Keys: bson.D{{Key: "at", Value: -1}},
	})

	createIndex(ctx, Reports, mongo.IndexModel{
		Keys: bson.D{{Key: "status", Value: 1}, {Key: "at", Value: -1}},
	})

	createIndex(ctx, Threads, mongo.IndexModel{
		Keys:    bson.D{{Key: "expire_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0),
	})

	createIndex(ctx, Threads, mongo.IndexModel{
		Keys: bson.D{{Key: "a_id", Value: 1}},
	})

	createIndex(ctx, Threads, mongo.IndexModel{
		Keys: bson.D{{Key: "b_id", Value: 1}},
	})

	createIndex(ctx, Targets, mongo.IndexModel{
		Keys:    bson.D{{Key: "token", Value: 1}},
		Options: options.Index().SetSparse(true),
	})

	createIndex(ctx, Users, mongo.IndexModel{
		Keys:    bson.D{{Key: "username", Value: 1}},
		Options: options.Index().SetSparse(true),
	})
}

func createIndex(ctx context.Context, col *mongo.Collection, model mongo.IndexModel) {
	_, err := col.Indexes().CreateOne(ctx, model)
	if err != nil {
		log.Printf("Warning: failed to create index on %s: %v", col.Name(), err)
	}
}
