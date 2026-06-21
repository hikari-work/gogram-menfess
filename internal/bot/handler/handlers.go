package handler

import (
	"context"
	"log"
	"time"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (h *Handler) HandleNewMessage(ctx context.Context, e tg.Entities, msgClass tg.MessageClass) error {
	msg, ok := msgClass.(*tg.Message)
	if !ok {
		return nil
	}
	log.Printf("Received message from ID %d: %s", msg.PeerID, msg.Message)

	// Cari/ambil userID dan info chat
	var userID int64
	var chatID int64
	var accessHash int64
	var chatType string // "channel", "chat", "user"

	switch p := msg.PeerID.(type) {
	case *tg.PeerUser:
		userID = p.UserID
		chatType = "user"
		if user, ok := e.Users[p.UserID]; ok {
			accessHash = user.AccessHash
		}
	case *tg.PeerChat:
		chatID = p.ChatID
		chatType = "chat"
	case *tg.PeerChannel:
		chatID = p.ChannelID
		chatType = "channel"
		if channel, ok := e.Channels[p.ChannelID]; ok {
			accessHash = channel.AccessHash
		}
	}

	// Simpan detail chat/user untuk kebutuhan resolusi peer nanti
	if chatType == "user" && accessHash != 0 {
		setFields := bson.M{
			"access_hash": accessHash,
		}
		if uObj, ok := e.Users[userID]; ok {
			setFields["first_name"] = uObj.FirstName
			setFields["last_name"] = uObj.LastName
			setFields["username"] = uObj.Username
		}
		_, upErr := db.Users.UpdateOne(ctx,
			bson.M{"_id": userID},
			bson.M{
				"$set": setFields,
				"$setOnInsert": bson.M{
					"points":     int32(15),
					"created_at": time.Now(),
				},
			},
			options.Update().SetUpsert(true),
		)
		logIfErr(upErr, "Users.UpdateOne upsert user info")
	}
	if chatID != 0 {
		updateFields := bson.M{"type": chatType}
		if accessHash != 0 {
			updateFields["access_hash"] = accessHash
		}
		_, thErr := db.Threads.UpdateOne(ctx,
			bson.M{"_id": chatID},
			bson.M{"$set": updateFields},
			options.Update().SetUpsert(true),
		)
		logIfErr(thErr, "Threads.UpdateOne upsert thread info")
	}

	if h.senderClient != nil {
		if chatType == "user" {
			// Cek perintah /cancel
			if msg.Message == "/cancel" {
				return h.handleCancelCommand(ctx, e, msg, userID)
			}

			// Cek apakah user sedang membalas komentar atau dalam state admin
			var state bson.M
			stateErr := db.States.FindOne(ctx, bson.M{"_id": userID}).Decode(&state)
			isUserAdmin := h.isAdmin(userID)

			if stateErr == nil {
				handled, err := h.handleUserState(ctx, e, msg, userID, state, isUserAdmin)
				if err != nil {
					return err
				}
				if handled {
					return nil
				}
			}

			// Jalankan alur /start, /status, /admin, atau confession biasa
			handledCmd, err := h.handlePrivateCommand(ctx, e, msg, userID, isUserAdmin)
			if err != nil {
				return err
			}
			if handledCmd {
				return nil
			}

			// Jika bukan command/state, ini adalah confession baru
			return h.handleConfessionSubmission(ctx, e, msg, userID, accessHash)
		} else {
			// Jika pesan dikirim di Group / Channel
			return h.handleGroupMessage(ctx, msg, chatID)
		}
	}
	return nil
}
