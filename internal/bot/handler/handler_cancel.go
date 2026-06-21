package handler

import (
	"context"
	"fmt"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
)

func (h *Handler) handleCancelCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	var state bson.M
	stateErr := db.States.FindOne(ctx, bson.M{"_id": userID}).Decode(&state)
	_, delErr := db.States.DeleteOne(ctx, bson.M{"_id": userID})
	logIfErr(delErr, "States.DeleteOne cancel")

	// Delete /cancel message to keep history clean
	_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
		Revoke: true,
		ID:     []int{msg.ID},
	})

	if stateErr == nil {
		action := fmt.Sprintf("%v", state["action"])
		promptMsgID := int32FromBSON(state["prompt_msg_id"])

		if promptMsgID != 0 {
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

			if action == "admin_waiting_config_reset" || action == "admin_waiting_config_cost" || action == "admin_waiting_config_reward" {
				settingsText, keyboard := h.getSettingsMenu(ctx, "❌ Pengubahan konfigurasi dibatalkan.")
				_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), settingsText, keyboard)
				return nil
			} else if action == "admin_waiting_userid" || action == "admin_waiting_custom_points" {
				adminText, keyboard := h.getAdminPanel("❌ Tindakan dibatalkan.")
				_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), adminText, keyboard)
				return nil
			}
		}
	}

	h.sendToUser(ctx, e, userID, "Aktivitas dibatalkan.")
	return nil
}
