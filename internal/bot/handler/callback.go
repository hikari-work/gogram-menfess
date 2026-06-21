package handler

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/telegram/message/html"
	"github.com/gotd/td/telegram/message/markup"
	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (h *Handler) HandleBotCallbackQuery(ctx context.Context, e tg.Entities, u *tg.UpdateBotCallbackQuery) error {
	action := string(u.Data)
	log.Printf("Received callback query from ID %d: %s", u.UserID, action)

	isUserAdmin := h.isAdmin(u.UserID)

	if isUserAdmin {
		if action == "adm_panel" {
			adminText, keyboard := h.getAdminPanel("")
			if user, ok := e.Users[u.UserID]; ok {
				inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
				_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, adminText, keyboard)
			}
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
			})
			return nil
		} else if action == "adm_settings_menu" {
			settingsText, keyboard := h.getSettingsMenu(ctx, "")
			if user, ok := e.Users[u.UserID]; ok {
				inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
				_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, settingsText, keyboard)
			}
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
			})
			return nil
		} else if action == "adm_set_reset" {
			_, setErr := db.States.UpdateOne(ctx,
				bson.M{"_id": u.UserID},
				bson.M{"$set": bson.M{
					"action":        "admin_waiting_config_reset",
					"prompt_msg_id": u.MsgID,
				}},
				options.Update().SetUpsert(true),
			)
			logIfErr(setErr, "States.UpdateOne adm_set_reset")
			if user, ok := e.Users[u.UserID]; ok {
				inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
				_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, "🔄 <b>Atur Reset Menfess Harian</b>\n\nSilakan ketikkan jumlah confession gratis per hari yang ingin diberikan ke pengguna (misal: 3):\n\nKetik <code>/cancel</code> untuk membatalkan.", nil)
			}
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
			})
			return nil
		} else if action == "adm_set_cost" {
			_, setErr := db.States.UpdateOne(ctx,
				bson.M{"_id": u.UserID},
				bson.M{"$set": bson.M{
					"action":        "admin_waiting_config_cost",
					"prompt_msg_id": u.MsgID,
				}},
				options.Update().SetUpsert(true),
			)
			logIfErr(setErr, "States.UpdateOne adm_set_cost")
			if user, ok := e.Users[u.UserID]; ok {
				inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
				_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, "💰 <b>Atur Biaya Kirim Menfess</b>\n\nSilakan ketikkan biaya poin untuk setiap pengiriman menfess (misal: 1):\n\nKetik <code>/cancel</code> untuk membatalkan.", nil)
			}
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
			})
			return nil
		} else if action == "adm_set_reward" {
			_, setErr := db.States.UpdateOne(ctx,
				bson.M{"_id": u.UserID},
				bson.M{"$set": bson.M{
					"action":        "admin_waiting_config_reward",
					"prompt_msg_id": u.MsgID,
				}},
				options.Update().SetUpsert(true),
			)
			logIfErr(setErr, "States.UpdateOne adm_set_reward")
			if user, ok := e.Users[u.UserID]; ok {
				inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
				_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, "🎁 <b>Atur Bonus Balasan Komentar</b>\n\nSilakan ketikkan bonus poin yang didapatkan ketika confession user menerima balasan (misal: 1):\n\nKetik <code>/cancel</code> untuk membatalkan.", nil)
			}
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
			})
			return nil
		} else if action == "adm_search" {
			_, setErr := db.States.UpdateOne(ctx,
				bson.M{"_id": u.UserID},
				bson.M{"$set": bson.M{
					"action":        "admin_waiting_userid",
					"prompt_msg_id": u.MsgID,
				}},
				options.Update().SetUpsert(true),
			)
			logIfErr(setErr, "States.UpdateOne adm_search")
			if user, ok := e.Users[u.UserID]; ok {
				inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
				_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, "🔍 <b>Cari & Ubah Poin User</b>\n\nSilakan kirimkan Telegram <b>User ID</b> target yang ingin Anda cari/ubah poinnya:\n\nKetik <code>/cancel</code> untuk membatalkan.", nil)
			}
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
			})
			return nil
		} else if action == "adm_stats" {
			totalUsers, totalUsersErr := db.Users.CountDocuments(ctx, bson.M{})
			logIfErr(totalUsersErr, "CountDocuments Users")
			totalPosts, totalPostsErr := db.Posts.CountDocuments(ctx, bson.M{})
			logIfErr(totalPostsErr, "CountDocuments Posts")
			totalDrafts, totalDraftsErr := db.Drafts.CountDocuments(ctx, bson.M{})
			logIfErr(totalDraftsErr, "CountDocuments Drafts")

			statsText := fmt.Sprintf("📊 <b>Statistik GoGram Menfess</b>\n\n"+
				"• Total Pengguna Terdaftar: <b>%d</b>\n"+
				"• Total Confession Terkirim: <b>%d</b>\n"+
				"• Total Draft Aktif: <b>%d</b>", totalUsers, totalPosts, totalDrafts)

			btnBack := markup.Callback("Kembali ke Panel", []byte("adm_panel"))
			keyboard := markup.InlineKeyboard(markup.Row(btnBack))

			if user, ok := e.Users[u.UserID]; ok {
				inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
				_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, statsText, keyboard)
			}
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
			})
			return nil
		} else if strings.HasPrefix(action, "adm_add:") {
			parts := strings.Split(action, ":")
			if len(parts) == 3 {
				targetID, err1 := strconv.ParseInt(parts[1], 10, 64)
				amount, err2 := strconv.Atoi(parts[2])
				if err1 == nil && err2 == nil {
					_, err := db.Users.UpdateOne(ctx,
						bson.M{"_id": targetID},
						bson.M{"$inc": bson.M{"points": int32(amount)}},
						options.Update().SetUpsert(true),
					)
					if err == nil {
						newPoints := h.GetUserPoints(ctx, targetID)
						resText := fmt.Sprintf("✅ <b>Poin Berhasil Diubah!</b>\n\n"+
							"• <b>User ID:</b> <code>%d</code>\n"+
							"• <b>Perubahan:</b> %+d poin\n"+
							"• <b>Poin Baru:</b> <b>%d</b> poin", targetID, amount, newPoints)

						btnBack := markup.Callback("Kembali ke Panel", []byte("adm_panel"))
						keyboard := markup.InlineKeyboard(markup.Row(btnBack))

						if user, ok := e.Users[u.UserID]; ok {
							inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
							_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, resText, keyboard)
						}

						// Kirim notifikasi ke user target jika ada
						var uDoc bson.M
						if db.Users.FindOne(ctx, bson.M{"_id": targetID}).Decode(&uDoc) == nil {
							uAccessHash := int64FromBSON(uDoc["access_hash"])
							userPeer := &tg.InputPeerUser{UserID: targetID, AccessHash: uAccessHash}
							_, sendErr := h.senderClient.To(userPeer).StyledText(ctx, html.String(nil, fmt.Sprintf("🔔 Poin Anda telah diubah oleh admin sebanyak <b>%+d poin</b>. (Poin saat ini: <b>%d poin</b>)", amount, newPoints)))
							logIfErr(sendErr, "StyledText adm_add notification")
						}
					} else {
						logIfErr(err, "Users.UpdateOne adm_add")
					}
				}
			}
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
				Message: "Poin diperbarui!",
			})
			return nil
		} else if strings.HasPrefix(action, "adm_custom:") {
			parts := strings.Split(action, ":")
			if len(parts) == 2 {
				targetID, err1 := strconv.ParseInt(parts[1], 10, 64)
				if err1 == nil {
					_, setErr := db.States.UpdateOne(ctx,
						bson.M{"_id": u.UserID},
						bson.M{"$set": bson.M{
							"action":         "admin_waiting_custom_points",
							"target_user_id": targetID,
							"prompt_msg_id":  u.MsgID,
						}},
						options.Update().SetUpsert(true),
					)
					logIfErr(setErr, "States.UpdateOne adm_custom")
					if user, ok := e.Users[u.UserID]; ok {
						inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
						_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, fmt.Sprintf("✍️ <b>Atur Poin Kustom</b>\n\nSilakan ketikkan jumlah poin baru untuk user <code>%d</code>:\n\nKetik <code>/cancel</code> untuk membatalkan.", targetID), nil)
					}
				}
			}
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
			})
			return nil
		}
	}

	if action == "send_confess" {
		settings := h.GetPointsSettings(ctx)

		// Potong poin secara atomik (check + deduct jadi 1 operasi).
		// FindOneAndUpdate dgn filter points >= cost mencegah race condition
		// dimana 2 request concurrent bisa sama2 lolos check sebelum deduct.
		var updatedUser bson.M
		deductErr := db.Users.FindOneAndUpdate(ctx,
			bson.M{
				"_id":    u.UserID,
				"points": bson.M{"$gte": settings.ConfessCost},
			},
			bson.M{"$inc": bson.M{"points": -settings.ConfessCost}},
			options.FindOneAndUpdate().SetReturnDocument(options.After),
		).Decode(&updatedUser)

		if deductErr != nil {
			if deductErr == mongo.ErrNoDocuments {
				_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
					QueryID: u.QueryID,
					Alert:   true,
					Message: fmt.Sprintf("Gagal mengirim: Poin Anda tidak mencukupi (minimal %d poin).", settings.ConfessCost),
				})
			} else {
				log.Printf("Failed to deduct points atomically: %v", deductErr)
				_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
					QueryID: u.QueryID,
					Alert:   true,
					Message: "Terjadi kesalahan internal saat memproses poin.",
				})
			}
			_, delErr := db.Drafts.DeleteOne(ctx, bson.M{"_id": u.UserID})
			logIfErr(delErr, "Drafts.DeleteOne send_confess deduct fail")
			_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
				Revoke: true,
				ID:     []int{u.MsgID},
			})
			return nil
		}

		newPoints := int32FromBSON(updatedUser["points"])

		// Cari draft confession di database
		var draft bson.M
		err := db.Drafts.FindOne(ctx, bson.M{"_id": u.UserID}).Decode(&draft)
		if err != nil {
			// Draft tidak ditemukan / expired — refund poin
			_, refundErr := db.Users.UpdateOne(ctx,
				bson.M{"_id": u.UserID},
				bson.M{"$inc": bson.M{"points": settings.ConfessCost}},
			)
			logIfErr(refundErr, "Users.UpdateOne refund draft missing")
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
				Alert:   true,
				Message: "Confession tidak ditemukan atau sudah kedaluwarsa. Poin telah dikembalikan.",
			})
			_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
				Revoke: true,
				ID:     []int{u.MsgID},
			})
			return nil
		}

		// Resolusi target channel
		inputChannel, _, err := h.resolveChannelTarget(ctx)
		if err != nil {
			log.Printf("Failed to resolve channel target: %v", err)
			_, refundErr := db.Users.UpdateOne(ctx,
				bson.M{"_id": u.UserID},
				bson.M{"$inc": bson.M{"points": settings.ConfessCost}},
			)
			logIfErr(refundErr, "Users.UpdateOne refund channel resolve fail")
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
				Alert:   true,
				Message: "Gagal mengirim: Target channel belum terdaftar di DB. Poin telah dikembalikan.",
			})
			return nil
		}

		var targetPeer tg.InputPeerClass
		switch ch := inputChannel.(type) {
		case *tg.InputChannel:
			targetPeer = &tg.InputPeerChannel{ChannelID: ch.ChannelID, AccessHash: ch.AccessHash}
		}

		// Dapatkan message IDs dari draft
		var messageIDs []int
		if idsVal, ok := draft["message_ids"]; ok {
			switch slice := idsVal.(type) {
			case bson.A:
				for _, item := range slice {
					messageIDs = append(messageIDs, int(int32FromBSON(item)))
				}
			}
		}

		var updates tg.UpdatesClass

		if len(messageIDs) == 0 {
			confessionText := fmt.Sprintf("%v", draft["text"])
			updates, err = h.senderClient.To(targetPeer).Text(ctx, confessionText)
		} else {
			var randomIDs []int64
			for i := 0; i < len(messageIDs); i++ {
				randomIDs = append(randomIDs, rand.Int63())
			}
			userAccessHash := int64FromBSON(draft["user_access_hash"])
			userPeer := &tg.InputPeerUser{UserID: u.UserID, AccessHash: userAccessHash}
			updates, err = h.client.API().MessagesForwardMessages(ctx, &tg.MessagesForwardMessagesRequest{
				FromPeer:   userPeer,
				ID:         messageIDs,
				ToPeer:     targetPeer,
				DropAuthor: true,
				RandomID:   randomIDs,
			})
		}

		if err != nil {
			log.Printf("Failed to send confession to channel: %v", err)
			_, refundErr := db.Users.UpdateOne(ctx,
				bson.M{"_id": u.UserID},
				bson.M{"$inc": bson.M{"points": settings.ConfessCost}},
			)
			logIfErr(refundErr, "Users.UpdateOne refund send fail")
			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
				Alert:   true,
				Message: "Gagal mengirim confession ke channel. Pastikan bot sudah menjadi Admin di channel target. Poin telah dikembalikan.",
			})
			return nil
		}

		// Cari/ekstrak message ID dari channel
		messageID := getMessageID(updates)

		// Catat ke database Posts
		_, err = db.Posts.InsertOne(ctx, bson.M{
			"message_id": messageID,
			"channel":    h.cfg.ChannelTarget,
			"text":       draft["text"],
			"sender_id":  u.UserID,
			"created_at": time.Now(),
		})
		if err != nil {
			log.Printf("Failed to log post to database: %v", err)
		}

		// Hapus draft
		_, delErr := db.Drafts.DeleteOne(ctx, bson.M{"_id": u.UserID})
		logIfErr(delErr, "Drafts.DeleteOne send_confess done")

		// Edit pesan konfirmasi menjadi info sukses
		if user, ok := e.Users[u.UserID]; ok {
			inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
			successText := fmt.Sprintf("Confession Anda telah berhasil dikirim ke channel! 🎉\n\n"+
				"💰 <b>Poin Anda saat ini:</b> <b>%d poin</b> (terpotong %d poin)", newPoints, settings.ConfessCost)
			_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, successText, nil)
		}

		_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
			QueryID: u.QueryID,
			Message: "Terkirim!",
		})

	} else if action == "cancel_confess" {
		_, delErr := db.Drafts.DeleteOne(ctx, bson.M{"_id": u.UserID})
		logIfErr(delErr, "Drafts.DeleteOne cancel_confess")
		_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
			Revoke: true,
			ID:     []int{u.MsgID},
		})
		_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
			QueryID: u.QueryID,
			Message: "Dibatalkan.",
		})
	} else if strings.HasPrefix(action, "rep:") {
		parts := strings.Split(action, ":")
		if len(parts) == 3 {
			targetMsgID, err1 := strconv.Atoi(parts[1])
			targetChatID, err2 := strconv.ParseInt(parts[2], 10, 64)
			if err1 != nil || err2 != nil {
				log.Printf("Failed to parse callback query reply data: %v, %v", err1, err2)
				_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
					QueryID: u.QueryID,
					Alert:   true,
					Message: "Gagal memproses tombol Balas.",
				})
				return nil
			}

			log.Printf("Setting state for user %d: replying to msg %d in chat %d", u.UserID, targetMsgID, targetChatID)

			_, err := db.States.UpdateOne(ctx,
				bson.M{"_id": u.UserID},
				bson.M{"$set": bson.M{
					"action":         "replying",
					"target_msg_id":  targetMsgID,
					"target_chat_id": targetChatID,
				}},
				options.Update().SetUpsert(true),
			)
			if err != nil {
				log.Printf("Failed to save state: %v", err)
				_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
					QueryID: u.QueryID,
					Alert:   true,
					Message: "Terjadi kesalahan internal.",
				})
				return nil
			}

			if user, ok := e.Users[u.UserID]; ok {
				inputPeer := &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
				_ = h.editMessageHTML(ctx, inputPeer, u.MsgID, "Silakan ketik balasan Anda sekarang.\n\nKetik <code>/cancel</code> jika ingin membatalkan.", nil)
			}

			_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
				QueryID: u.QueryID,
				Message: "Menunggu balasan...",
			})
		}
		return nil
	} else if action == "ignore_reply" {
		_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
			Revoke: true,
			ID:     []int{u.MsgID},
		})
		_, _ = h.client.API().MessagesSetBotCallbackAnswer(ctx, &tg.MessagesSetBotCallbackAnswerRequest{
			QueryID: u.QueryID,
			Message: "Diabaikan.",
		})
		return nil
	}

	return nil
}