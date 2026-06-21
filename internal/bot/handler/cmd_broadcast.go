package handler

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
)

func (h *Handler) handleBroadcastCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	replyHeader, isReply := msg.GetReplyTo()
	if !isReply {
		h.sendToUser(ctx, e, userID, "⚠️ <b>Gagal:</b> Gunakan command <code>/broadcast</code> dengan membalas (reply) ke pesan yang ingin Anda siarkan.")
		return nil
	}

	var replyMsgID int
	if header, ok := replyHeader.(*tg.MessageReplyHeader); ok {
		replyMsgID = header.ReplyToMsgID
	}
	if replyMsgID == 0 {
		h.sendToUser(ctx, e, userID, "⚠️ <b>Gagal:</b> Detail pesan yang dibalas tidak ditemukan.")
		return nil
	}

	// Ambil list user dari DB
	cursor, err := db.Users.Find(ctx, bson.M{})
	if err != nil {
		h.sendToUser(ctx, e, userID, "❌ Gagal mengambil daftar pengguna dari database.")
		return nil
	}

	var users []bson.M
	if err := cursor.All(ctx, &users); err != nil {
		h.sendToUser(ctx, e, userID, "❌ Gagal membaca daftar pengguna dari database.")
		return nil
	}

	totalUsers := len(users)
	h.sendToUser(ctx, e, userID, fmt.Sprintf("📢 <b>Memulai broadcast...</b>\n\nSedang mengirim pesan ke <b>%d</b> pengguna di latar belakang dengan jeda 0.5 detik.", totalUsers))

	// Jalankan broadcast di goroutine latar belakang
	go func(adminID int64, adminAccessHash int64, forwardMsgID int, targetUsers []bson.M) {
		bgCtx := context.Background()
		successCount := 0
		failCount := 0

		adminPeer := &tg.InputPeerUser{UserID: adminID, AccessHash: adminAccessHash}

		for _, uDoc := range targetUsers {
			targetID := int64FromBSON(uDoc["_id"])
			targetHash := int64FromBSON(uDoc["access_hash"])

			// Jangan kirim ke diri admin sendiri
			if targetID == adminID {
				continue
			}

			targetPeer := &tg.InputPeerUser{UserID: targetID, AccessHash: targetHash}

			randomID := rand.Int63()
			_, errForward := h.client.API().MessagesForwardMessages(bgCtx, &tg.MessagesForwardMessagesRequest{
				FromPeer:   adminPeer,
				ID:         []int{forwardMsgID},
				ToPeer:     targetPeer,
				DropAuthor: true, // forward anonymously
				RandomID:   []int64{randomID},
			})

			if errForward != nil {
				log.Printf("Broadcast failed to user %d: %v", targetID, errForward)
				failCount++
			} else {
				successCount++
			}

			// Jeda 0.5 detik (500 ms) sesuai rate limit
			time.Sleep(500 * time.Millisecond)
		}

		// Kirim laporan akhir ke admin
		reportText := fmt.Sprintf("✅ <b>Broadcast selesai!</b>\n\n"+
			"• Total Target : <b>%d</b>\n"+
			"• Sukses Terkirim : <b>%d</b>\n"+
			"• Gagal : <b>%d</b>", totalUsers-1, successCount, failCount)

		// Ambil access hash admin kembali untuk mengirim laporan
		adminTargetPeer := &tg.InputPeerUser{UserID: adminID, AccessHash: adminAccessHash}
		_, _ = h.senderClient.To(adminTargetPeer).Text(bgCtx, reportText)

	}(userID, h.getUserAccessHash(ctx, userID), replyMsgID, users)

	return nil
}

// Helper to fetch user's access hash from DB if not available in memory
func (h *Handler) getUserAccessHash(ctx context.Context, userID int64) int64 {
	var uDoc bson.M
	if db.Users.FindOne(ctx, bson.M{"_id": userID}).Decode(&uDoc) == nil {
		return int64FromBSON(uDoc["access_hash"])
	}
	return 0
}
