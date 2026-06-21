package handler

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/telegram/message/html"
	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
)

func (h *Handler) handleSetPointCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	parts := strings.Fields(msg.Message)
	if len(parts) == 3 {
		targetID, err1 := strconv.ParseInt(parts[1], 10, 64)
		pointsVal, err2 := strconv.Atoi(parts[2])
		if err1 == nil && err2 == nil {
			err := h.SetUserPoints(ctx, targetID, int32(pointsVal))
			if err != nil {
				h.sendToUser(ctx, e, userID, "❌ Gagal mengupdate poin pengguna.")
			} else {
				h.sendToUser(ctx, e, userID, fmt.Sprintf("✅ Berhasil mengatur poin user <code>%d</code> menjadi <b>%d</b>.", targetID, pointsVal))
				// Notifikasi ke user bersangkutan
				var uAccessHash int64
				var uDoc bson.M
				if db.Users.FindOne(ctx, bson.M{"_id": targetID}).Decode(&uDoc) == nil {
					uAccessHash = int64FromBSON(uDoc["access_hash"])
					userPeer := &tg.InputPeerUser{UserID: targetID, AccessHash: uAccessHash}
					_, sendErr := h.senderClient.To(userPeer).StyledText(ctx, html.String(nil, fmt.Sprintf("🔔 Poin Anda telah diatur oleh admin menjadi <b>%d poin</b>.", pointsVal)))
						logIfErr(sendErr, "StyledText setpoint notification")
				}
			}
			return nil
		}
	}
	h.sendToUser(ctx, e, userID, "⚠️ Format salah. Gunakan: <code>/setpoint &lt;user_id&gt; &lt;jumlah&gt;</code>")
	return nil
}

func (h *Handler) handleAddPointCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	parts := strings.Fields(msg.Message)
	if len(parts) == 3 {
		targetID, err1 := strconv.ParseInt(parts[1], 10, 64)
		pointsVal, err2 := strconv.Atoi(parts[2])
		if err1 == nil && err2 == nil {
			newPoints, err := h.AddUserPoints(ctx, targetID, int32(pointsVal))
			if err != nil {
				h.sendToUser(ctx, e, userID, "❌ Gagal menambahkan poin pengguna.")
			} else {
				h.sendToUser(ctx, e, userID, fmt.Sprintf("✅ Berhasil menambahkan <b>%+d</b> poin ke user <code>%d</code>. (Poin saat ini: <b>%d</b>)", pointsVal, targetID, newPoints))
				// Notifikasi ke user bersangkutan
				var uAccessHash int64
				var uDoc bson.M
				if db.Users.FindOne(ctx, bson.M{"_id": targetID}).Decode(&uDoc) == nil {
					uAccessHash = int64FromBSON(uDoc["access_hash"])
					userPeer := &tg.InputPeerUser{UserID: targetID, AccessHash: uAccessHash}
					_, sendErr2 := h.senderClient.To(userPeer).StyledText(ctx, html.String(nil, fmt.Sprintf("🔔 Anda mendapatkan <b>%+d</b> poin dari admin. (Poin saat ini: <b>%d poin</b>)", pointsVal, newPoints)))
					logIfErr(sendErr2, "StyledText addpoint notification")
				}
			}
			return nil
		}
	}
	h.sendToUser(ctx, e, userID, "⚠️ Format salah. Gunakan: <code>/addpoint &lt;user_id&gt; &lt;jumlah&gt;</code>")
	return nil
}

func (h *Handler) handleCekPointCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	parts := strings.Fields(msg.Message)
	if len(parts) == 2 {
		targetID, err1 := strconv.ParseInt(parts[1], 10, 64)
		if err1 == nil {
			pointsVal := h.GetUserPoints(ctx, targetID)
			h.sendToUser(ctx, e, userID, fmt.Sprintf("🔍 Poin untuk user <code>%d</code> adalah: <b>%d poin</b>.", targetID, pointsVal))
			return nil
		}
	}
	h.sendToUser(ctx, e, userID, "⚠️ Format salah. Gunakan: <code>/cekpoint &lt;user_id&gt;</code>")
	return nil
}
