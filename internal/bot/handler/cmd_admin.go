package handler

import (
	"context"
	"log"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/telegram/message/html"
	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
)

func (h *Handler) handleAdminCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	adminText, keyboard := h.getAdminPanel("")

	var userPeer tg.InputPeerClass
	if user, ok := e.Users[userID]; ok {
		userPeer = &tg.InputPeerUser{UserID: userID, AccessHash: user.AccessHash}
	} else {
		var meDoc bson.M
		var uAccessHash int64
		if db.Users.FindOne(ctx, bson.M{"_id": userID}).Decode(&meDoc) == nil {
			uAccessHash = int64FromBSON(meDoc["access_hash"])
		}
		userPeer = &tg.InputPeerUser{UserID: userID, AccessHash: uAccessHash}
	}

	_, err := h.senderClient.To(userPeer).Markup(keyboard).StyledText(ctx, html.String(nil, adminText))
	if err != nil {
		log.Printf("Failed to send admin menu: %v", err)
	}
	return nil
}
