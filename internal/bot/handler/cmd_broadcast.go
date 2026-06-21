package handler

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"runtime/debug"
	"time"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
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

	// Count total users first, then iterate with cursor to avoid loading all into memory
	totalUsers, countErr := db.Users.CountDocuments(ctx, bson.M{})
	if countErr != nil {
		h.sendToUser(ctx, e, userID, "❌ Gagal menghitung jumlah pengguna dari database.")
		return nil
	}

	cursor, err := db.Users.Find(ctx, bson.M{})
	if err != nil {
		h.sendToUser(ctx, e, userID, "❌ Gagal mengambil daftar pengguna dari database.")
		return nil
	}

	h.sendToUser(ctx, e, userID, fmt.Sprintf("📢 <b>Memulai broadcast...</b>\n\nSedang mengirim pesan ke <b>%d</b> pengguna di latar belakang dengan jeda 0.5 detik.", totalUsers))

	// Jalankan broadcast di goroutine latar belakang dengan context yang di-propagate
	go func(ctx context.Context, adminID int64, adminAccessHash int64, forwardMsgID int, cursor *mongo.Cursor) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("PANIC in broadcast goroutine: %v\n%s", r, debug.Stack())
			}
			err := cursor.Close(ctx)
			if err != nil {
				return
			}
		}()

		successCount := 0
		failCount := 0
		processedCount := 0

		adminPeer := &tg.InputPeerUser{UserID: adminID, AccessHash: adminAccessHash}

		for cursor.Next(ctx) {
			select {
			case <-ctx.Done():
				log.Println("Broadcast cancelled due to shutdown")
				return
			default:
			}

			var uDoc bson.M
			if decodeErr := cursor.Decode(&uDoc); decodeErr != nil {
				log.Printf("Broadcast: failed to decode user doc: %v", decodeErr)
				continue
			}

			targetID := int64FromBSON(uDoc["_id"])
			targetHash := int64FromBSON(uDoc["access_hash"])

			// Jangan kirim ke diri admin sendiri
			if targetID == adminID || targetHash == 0 {
				continue
			}

			targetPeer := &tg.InputPeerUser{UserID: targetID, AccessHash: targetHash}

			randomID := rand.Int63()
			_, errForward := h.client.API().MessagesForwardMessages(ctx, &tg.MessagesForwardMessagesRequest{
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
			processedCount++

			// Jeda 0.5 detik (500 ms) sesuai rate limit
			time.Sleep(500 * time.Millisecond)
		}

		// Kirim laporan akhir ke admin
		reportText := fmt.Sprintf("✅ <b>Broadcast selesai!</b>\n\n"+
			"• Total Target : <b>%d</b>\n"+
			"• Diproses : <b>%d</b>\n"+
			"• Sukses Terkirim : <b>%d</b>\n"+
			"• Gagal : <b>%d</b>", int(totalUsers)-1, processedCount, successCount, failCount)

		// Ambil access hash admin kembali untuk mengirim laporan
		adminTargetPeer := &tg.InputPeerUser{UserID: adminID, AccessHash: adminAccessHash}
		_, reportErr := h.senderClient.To(adminTargetPeer).Text(ctx, reportText)
		logIfErr(reportErr, "sender.Text broadcast report")

	}(ctx, userID, h.getUserAccessHash(ctx, userID), replyMsgID, cursor)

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
