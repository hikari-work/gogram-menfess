package handler

import (
	"context"
	"fmt"
	"log"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/telegram/message/html"
	"github.com/gotd/td/telegram/message/markup"
	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (h *Handler) handleGroupMessage(ctx context.Context, msg *tg.Message, chatID int64) error {
	// Jika pesan dikirim di Group / Channel
	if fwd, ok := msg.GetFwdFrom(); ok {
		if fwd.ChannelPost != 0 {
			// Petakan ID postingan channel ke ID pesan di group/chat diskusi
			_, err := db.Posts.UpdateOne(ctx,
				bson.M{"message_id": fwd.ChannelPost},
				bson.M{"$set": bson.M{"group_message_id": msg.ID}},
			)
			if err == nil {
				log.Printf("Mapped channel post ID %d to group message ID %d", fwd.ChannelPost, msg.ID)
			}
		}
	}

	// Cek apakah pesan ini merespons (reply) ke postingan confession
	var repliedMsgID int
	var threadTopID int
	if replyHeader, ok := msg.GetReplyTo(); ok {
		switch header := replyHeader.(type) {
		case *tg.MessageReplyHeader:
			repliedMsgID = header.ReplyToMsgID
			if topID, ok := header.GetReplyToTopID(); ok {
				threadTopID = topID
			}
		}
	}

	targetPostMsgID := repliedMsgID
	if threadTopID != 0 {
		targetPostMsgID = threadTopID
	}

	if targetPostMsgID != 0 {
		log.Printf("Detected reply: repliedMsgID=%d, threadTopID=%d, targetPostMsgID=%d in chat %d", repliedMsgID, threadTopID, targetPostMsgID, chatID)
		var post bson.M
		err := db.Posts.FindOne(ctx, bson.M{
			"$or": []bson.M{
				{"group_message_id": targetPostMsgID},
				{"message_id": targetPostMsgID},
			},
		}).Decode(&post)
		if err == nil {
			originalSenderID := int64FromBSON(post["sender_id"])

			// Dapatkan ID pengirim komentar
			var replierID int64
			if msg.FromID != nil {
				switch f := msg.FromID.(type) {
				case *tg.PeerUser:
					replierID = f.UserID
				case *tg.PeerChannel:
					replierID = f.ChannelID
				}
			}

			log.Printf("Found corresponding post in DB. originalSenderID=%d, replierID=%d", originalSenderID, replierID)

			// Kirim notifikasi jika pengirim komentar bukan pembuat confession itu sendiri
			if replierID != originalSenderID && originalSenderID != 0 {
				log.Printf("Notifying original sender %d about reply from %d", originalSenderID, replierID)

				settings := h.GetPointsSettings(ctx)
				// Tambahkan poin bonus ke originalSenderID karena confession-nya dibalas
				_, rewardErr := db.Users.UpdateOne(ctx,
					bson.M{"_id": originalSenderID},
					bson.M{"$inc": bson.M{"points": settings.ReplyReward}},
					options.Update().SetUpsert(true),
				)
				logIfErr(rewardErr, "Users.UpdateOne reply reward")
				newPoints := h.GetUserPoints(ctx, originalSenderID)

				notificationText := fmt.Sprintf("🤫 <b>Seseorang membalas confession Anda:</b>\n\n\"%s\"\n\nApakah Anda ingin membalas komentar ini?\n\n🎁 <b>Anda mendapatkan +%d poin!</b> (Total Poin: <b>%d</b>)", escapeHTML(msg.Message), settings.ReplyReward, newPoints)

				// Kirim inline keyboard: Balas dan Abaikan
				callbackData := fmt.Sprintf("rep:%d:%d", msg.ID, chatID)
				btnReply := markup.Callback("Balas", []byte(callbackData))
				btnIgnore := markup.Callback("Abaikan", []byte("ignore_reply"))
				row := markup.Row(btnReply, btnIgnore)
				keyboard := markup.InlineKeyboard(row)

				// Cari access hash user
				var userAccessHash int64
				var uDoc bson.M
				uErr := db.Users.FindOne(ctx, bson.M{"_id": originalSenderID}).Decode(&uDoc)
				if uErr == nil {
					userAccessHash = int64FromBSON(uDoc["access_hash"])
				}

				userPeer := &tg.InputPeerUser{UserID: originalSenderID, AccessHash: userAccessHash}
				_, sendErr := h.senderClient.To(userPeer).Markup(keyboard).StyledText(ctx, html.String(nil, notificationText))
				if sendErr != nil {
					log.Printf("Failed to notify user %d: %v", originalSenderID, sendErr)
				}
			} else {
				log.Printf("Skipping notification: replierID (%d) == originalSenderID (%d) or originalSenderID is 0", replierID, originalSenderID)
			}
		} else {
			log.Printf("No matching post found in database for targetPostMsgID %d: %v", targetPostMsgID, err)
		}
	}
	return nil
}
