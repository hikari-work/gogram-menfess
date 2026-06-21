package handler

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/telegram/message/html"
	"github.com/gotd/td/telegram/message/markup"
	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (h *Handler) handleUserState(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64, state bson.M, isUserAdmin bool) (bool, error) {
	action := fmt.Sprintf("%v", state["action"])

	if action == "replying" {
		targetMsgID := int32FromBSON(state["target_msg_id"])
		targetChatID := int64FromBSON(state["target_chat_id"])

		log.Printf("User %d is sending a reply to msg %d in chat %d", userID, targetMsgID, targetChatID)

		var thread bson.M
		dbErr := db.Threads.FindOne(ctx, bson.M{"_id": targetChatID}).Decode(&thread)
		if dbErr == nil {
			aHash := int64FromBSON(thread["access_hash"])
			cType := thread["type"].(string)

			var targetPeer tg.InputPeerClass
			switch cType {
			case "channel":
				targetPeer = &tg.InputPeerChannel{ChannelID: targetChatID, AccessHash: aHash}
			case "chat":
				targetPeer = &tg.InputPeerChat{ChatID: targetChatID}
			case "user":
				targetPeer = &tg.InputPeerUser{UserID: targetChatID, AccessHash: aHash}
			}

			if targetPeer != nil {
				_, err := h.senderClient.To(targetPeer).Reply(int(targetMsgID)).Text(ctx, msg.Message)
				if err != nil {
					log.Printf("Failed to send reply to chat: %v", err)
					h.sendToUser(ctx, e, userID, "Gagal mengirim balasan. Pastikan bot masih berada di grup tersebut.")
				} else {
					h.sendToUser(ctx, e, userID, "Balasan Anda telah berhasil dikirim! 🚀")
				}
			}
		} else {
			log.Printf("Failed to find target chat thread in DB: %v", dbErr)
			h.sendToUser(ctx, e, userID, "Gagal mengirim balasan: Detail chat tujuan tidak ditemukan.")
		}

		// Hapus state
		_, delErr := db.States.DeleteOne(ctx, bson.M{"_id": userID})
	logIfErr(delErr, "States.DeleteOne")
		return true, nil
	}

	if isUserAdmin {
		if action == "admin_waiting_userid" {
			// Admin memasukkan user ID
			targetIDStr := strings.TrimSpace(msg.Message)
			targetID, err := strconv.ParseInt(targetIDStr, 10, 64)

			promptMsgID := int32FromBSON(state["prompt_msg_id"])

			// Delete input message
			_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
				Revoke: true,
				ID:     []int{msg.ID},
			})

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

			if err != nil {
				if promptMsgID != 0 {
					_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), "❌ ID tidak valid.\n\n🔍 <b>Cari & Ubah Poin User</b>\n\nSilakan kirimkan Telegram <b>User ID</b> target yang ingin Anda cari/ubah poinnya:\n\nKetik <code>/cancel</code> untuk membatalkan.", nil)
				} else {
					h.sendToUser(ctx, e, userID, "❌ ID tidak valid. Silakan kirimkan angka User ID yang benar:")
				}
				return true, nil
			}

			// Cek user
			var uDoc bson.M
			userFound := db.Users.FindOne(ctx, bson.M{"_id": targetID}).Decode(&uDoc) == nil
			pointsVal := h.GetUserPoints(ctx, targetID)

			statusStr := "Belum terdaftar di bot"
			if userFound {
				statusStr = "Terdaftar"
			}

			adminText := fmt.Sprintf("🔍 <b>Hasil Pencarian User:</b>\n\n"+
				"• <b>User ID:</b> <code>%d</code>\n"+
				"• <b>Status:</b> %s\n"+
				"• <b>Poin Saat Ini:</b> <b>%d</b>\n\n"+
				"Silakan pilih aksi di bawah untuk mengubah poin:", targetID, statusStr, pointsVal)

			// Tombol ubah poin
			btnP5 := markup.Callback("+5 Poin", []byte(fmt.Sprintf("adm_add:%d:5", targetID)))
			btnM5 := markup.Callback("-5 Poin", []byte(fmt.Sprintf("adm_add:%d:-5", targetID)))
			btnP10 := markup.Callback("+10 Poin", []byte(fmt.Sprintf("adm_add:%d:10", targetID)))
			btnM10 := markup.Callback("-10 Poin", []byte(fmt.Sprintf("adm_add:%d:-10", targetID)))
			btnCustom := markup.Callback("Set Kustom", []byte(fmt.Sprintf("adm_custom:%d", targetID)))
			btnBatal := markup.Callback("Kembali ke Panel", []byte("adm_panel"))

			keyboard := markup.InlineKeyboard(
				markup.Row(btnP5, btnM5),
				markup.Row(btnP10, btnM10),
				markup.Row(btnCustom, btnBatal),
			)

			// Reset state
			_, delErr := db.States.DeleteOne(ctx, bson.M{"_id": userID})
	logIfErr(delErr, "States.DeleteOne")

			if promptMsgID != 0 {
				_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), adminText, keyboard)
			} else {
				_, sendErr := h.senderClient.To(userPeer).Markup(keyboard).StyledText(ctx, html.String(nil, adminText))
				logIfErr(sendErr, "sendToUser admin result")
			}
			return true, nil
		}

		if action == "admin_waiting_custom_points" {
			// Admin memasukkan jumlah kustom
			targetID := int64FromBSON(state["target_user_id"])
			pointsStr := strings.TrimSpace(msg.Message)
			pointsVal, err := strconv.Atoi(pointsStr)

			promptMsgID := int32FromBSON(state["prompt_msg_id"])

			// Delete input message
			_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
				Revoke: true,
				ID:     []int{msg.ID},
			})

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

			if err != nil {
				if promptMsgID != 0 {
					_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), fmt.Sprintf("❌ Jumlah kustom tidak valid.\n\n✍️ <b>Atur Poin Kustom</b>\n\nSilakan ketikkan jumlah poin baru untuk user <code>%d</code>:\n\nKetik <code>/cancel</code> untuk membatalkan.", targetID), nil)
				} else {
					h.sendToUser(ctx, e, userID, "❌ Jumlah kustom tidak valid. Silakan ketik angka jumlah poin baru:")
				}
				return true, nil
			}

			errUpdate := h.SetUserPoints(ctx, targetID, int32(pointsVal))
			var resText string
			if errUpdate != nil {
				resText = "❌ Gagal mengupdate poin pengguna."
			} else {
				resText = fmt.Sprintf("✅ Berhasil mengatur poin user <code>%d</code> menjadi <b>%d</b>.", targetID, pointsVal)

				// Notifikasi ke user bersangkutan
				var uAccessHash int64
				var uDoc bson.M
				if db.Users.FindOne(ctx, bson.M{"_id": targetID}).Decode(&uDoc) == nil {
					uAccessHash = int64FromBSON(uDoc["access_hash"])
					targetUserPeer := &tg.InputPeerUser{UserID: targetID, AccessHash: uAccessHash}
					_, sendErr := h.senderClient.To(targetUserPeer).StyledText(ctx, html.String(nil, fmt.Sprintf("🔔 Poin Anda telah diatur oleh admin menjadi <b>%d poin</b>.", pointsVal)))
					logIfErr(sendErr, "StyledText setpoint notification")
				}
			}

			adminText, keyboard := h.getAdminPanel(resText)
			if promptMsgID != 0 {
				_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), adminText, keyboard)
			} else {
				_, sendErr := h.senderClient.To(userPeer).Markup(keyboard).StyledText(ctx, html.String(nil, adminText))
				logIfErr(sendErr, "sendToUser admin result")
			}

			_, delErr := db.States.DeleteOne(ctx, bson.M{"_id": userID})
	logIfErr(delErr, "States.DeleteOne")
			return true, nil
		}

		if action == "admin_waiting_config_reset" {
			valStr := strings.TrimSpace(msg.Message)
			val, err := strconv.Atoi(valStr)

			promptMsgID := int32FromBSON(state["prompt_msg_id"])

			// Delete input message
			_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
				Revoke: true,
				ID:     []int{msg.ID},
			})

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

			if err != nil || val < 0 {
				if promptMsgID != 0 {
					_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), "❌ Angka tidak valid.\n\n🔄 <b>Atur Reset Menfess Harian</b>\n\nSilakan ketikkan jumlah confession gratis per hari yang ingin diberikan ke pengguna (misal: 3):\n\nKetik <code>/cancel</code> untuk membatalkan.", nil)
				} else {
					h.sendToUser(ctx, e, userID, "❌ Angka tidak valid. Silakan ketik angka jumlah reset menfess harian:")
				}
				return true, nil
			}

			_, errUpdate := db.SettingsCol.UpdateOne(ctx,
				bson.M{"_id": "points_config"},
				bson.M{"$set": bson.M{"reset_confessions_count": int32(val)}},
				options.Update().SetUpsert(true),
			)

			var successMsg string
			if errUpdate != nil {
				successMsg = "❌ Gagal memperbarui pengaturan reset harian."
			} else {
				successMsg = fmt.Sprintf("✅ Berhasil memperbarui reset harian menjadi <b>%d kali kirim</b> per hari.", val)
			}

			if promptMsgID != 0 {
				settingsText, keyboard := h.getSettingsMenu(ctx, successMsg)
				_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), settingsText, keyboard)
			} else {
				h.sendToUser(ctx, e, userID, successMsg)
			}

			_, delErr := db.States.DeleteOne(ctx, bson.M{"_id": userID})
	logIfErr(delErr, "States.DeleteOne")
			return true, nil
		}

		if action == "admin_waiting_config_cost" {
			valStr := strings.TrimSpace(msg.Message)
			val, err := strconv.Atoi(valStr)

			promptMsgID := int32FromBSON(state["prompt_msg_id"])

			// Delete input message
			_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
				Revoke: true,
				ID:     []int{msg.ID},
			})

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

			if err != nil || val < 0 {
				if promptMsgID != 0 {
					_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), "❌ Angka tidak valid.\n\n💰 <b>Atur Biaya Kirim Menfess</b>\n\nSilakan ketikkan biaya poin untuk setiap pengiriman menfess (misal: 1):\n\nKetik <code>/cancel</code> untuk membatalkan.", nil)
				} else {
					h.sendToUser(ctx, e, userID, "❌ Angka tidak valid. Silakan ketik angka biaya kirim menfess:")
				}
				return true, nil
			}

			_, errUpdate := db.SettingsCol.UpdateOne(ctx,
				bson.M{"_id": "points_config"},
				bson.M{"$set": bson.M{"confess_cost": int32(val)}},
				options.Update().SetUpsert(true),
			)

			var successMsg string
			if errUpdate != nil {
				successMsg = "❌ Gagal memperbarui biaya kirim menfess."
			} else {
				successMsg = fmt.Sprintf("✅ Berhasil memperbarui biaya kirim menfess menjadi <b>%d poin</b>.", val)
			}

			if promptMsgID != 0 {
				settingsText, keyboard := h.getSettingsMenu(ctx, successMsg)
				_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), settingsText, keyboard)
			} else {
				h.sendToUser(ctx, e, userID, successMsg)
			}

			_, delErr := db.States.DeleteOne(ctx, bson.M{"_id": userID})
	logIfErr(delErr, "States.DeleteOne")
			return true, nil
		}

		if action == "admin_waiting_config_reward" {
			valStr := strings.TrimSpace(msg.Message)
			val, err := strconv.Atoi(valStr)

			promptMsgID := int32FromBSON(state["prompt_msg_id"])

			// Delete input message
			_, _ = h.client.API().MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
				Revoke: true,
				ID:     []int{msg.ID},
			})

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

			if err != nil || val < 0 {
				if promptMsgID != 0 {
					_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), "❌ Angka tidak valid.\n\n🎁 <b>Atur Bonus Balasan Komentar</b>\n\nSilakan ketikkan bonus poin yang didapatkan ketika confession user menerima balasan (misal: 1):\n\nKetik <code>/cancel</code> untuk membatalkan.", nil)
				} else {
					h.sendToUser(ctx, e, userID, "❌ Angka tidak valid. Silakan ketik angka bonus balasan:")
				}
				return true, nil
			}

			_, errUpdate := db.SettingsCol.UpdateOne(ctx,
				bson.M{"_id": "points_config"},
				bson.M{"$set": bson.M{"reply_reward": int32(val)}},
				options.Update().SetUpsert(true),
			)

			var successMsg string
			if errUpdate != nil {
				successMsg = "❌ Gagal memperbarui bonus balasan."
			} else {
				successMsg = fmt.Sprintf("✅ Berhasil memperbarui bonus balasan menjadi <b>%d poin</b>.", val)
			}

			if promptMsgID != 0 {
				settingsText, keyboard := h.getSettingsMenu(ctx, successMsg)
				_ = h.editMessageHTML(ctx, userPeer, int(promptMsgID), settingsText, keyboard)
			} else {
				h.sendToUser(ctx, e, userID, successMsg)
			}

			_, delErr := db.States.DeleteOne(ctx, bson.M{"_id": userID})
	logIfErr(delErr, "States.DeleteOne")
			return true, nil
		}
	}

	return false, nil
}
