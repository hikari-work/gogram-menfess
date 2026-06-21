package handler

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/telegram/message/html"
	"github.com/gotd/td/telegram/message/markup"
	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (h *Handler) resolveChannelTarget(ctx context.Context) (tg.InputChannelClass, string, error) {
	target := h.cfg.ChannelTarget
	if target == "" {
		return nil, "", fmt.Errorf("target channel is empty")
	}

	// 1. Check if it's a channel ID (starts with -100 or is a number)
	cleanTarget := target
	isID := false
	if strings.HasPrefix(target, "-100") {
		cleanTarget = strings.TrimPrefix(target, "-100")
		isID = true
	} else if _, err := strconv.ParseInt(target, 10, 64); err == nil {
		isID = true
	}

	if isID {
		channelID, err := strconv.ParseInt(cleanTarget, 10, 64)
		if err != nil {
			return nil, "", fmt.Errorf("invalid channel ID: %v", err)
		}

		// Look up in database Threads
		var thread bson.M
		dbErr := db.Threads.FindOne(ctx, bson.M{"_id": channelID}).Decode(&thread)
		if dbErr != nil {
			return nil, "", fmt.Errorf("channel ID %d access hash not found in database. Please send a message or add the bot to the channel first", channelID)
		}

		aHash := int64FromBSON(thread["access_hash"])

		// Coba ekspor link undangan jika private channel
		inviteLink := fmt.Sprintf("https://t.me/c/%d/1", channelID)
		inviteResp, err := h.client.API().MessagesExportChatInvite(ctx, &tg.MessagesExportChatInviteRequest{
			Peer: &tg.InputPeerChannel{ChannelID: channelID, AccessHash: aHash},
		})
		if err == nil {
			switch inv := inviteResp.(type) {
			case *tg.ChatInviteExported:
				inviteLink = inv.Link
			}
		}

		return &tg.InputChannel{ChannelID: channelID, AccessHash: aHash}, inviteLink, nil
	}

	// 2. Otherwise, treat as username (e.g. @my_channel or my_channel)
	username := target
	if !strings.HasPrefix(username, "@") {
		username = "@" + username
	}

	peer, err := h.senderClient.Resolve(username).AsInputPeer(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("failed to resolve channel username %s: %v", username, err)
	}

	switch p := peer.(type) {
	case *tg.InputPeerChannel:
		return &tg.InputChannel{ChannelID: p.ChannelID, AccessHash: p.AccessHash}, fmt.Sprintf("https://t.me/%s", strings.TrimPrefix(username, "@")), nil
	}

	return nil, "", fmt.Errorf("resolved peer is not a channel: %T", peer)
}

func (h *Handler) checkUserJoinedChannel(ctx context.Context, channel tg.InputChannelClass, userID int64, userAccessHash int64) (bool, error) {
	participantPeer := &tg.InputPeerUser{UserID: userID, AccessHash: userAccessHash}

	_, err := h.client.API().ChannelsGetParticipant(ctx, &tg.ChannelsGetParticipantRequest{
		Channel:     channel,
		Participant: participantPeer,
	})
	if err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "USER_NOT_PARTICIPANT") {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func hasHashtag(text string) bool {
	for i := 0; i < len(text)-1; i++ {
		if text[i] == '#' {
			next := text[i+1]
			if (next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z') || (next >= '0' && next <= '9') || next == '_' {
				return true
			}
		}
	}
	return false
}

func (h *Handler) handleConfessionSubmission(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64, uAccessHash int64) error {
	// Cek apakah pesan menyertakan hashtag jika single message atau item pertama album
	groupedID, isAlbum := msg.GetGroupedID()
	isFirstOfAlbum := false
	if isAlbum {
		var existingDraft bson.M
		findErr := db.Drafts.FindOne(ctx, bson.M{"_id": userID, "grouped_id": groupedID}).Decode(&existingDraft)
		if findErr != nil {
			isFirstOfAlbum = true
		}
	}

	if !isAlbum || isFirstOfAlbum {
		if !hasHashtag(msg.Message) {
			h.sendToUser(ctx, e, userID, "⚠️ <b>Gagal mengirim confession!</b>\n\nPesan confession Anda harus menyertakan setidaknya satu hashtag (misal: <code>#menfess</code>, <code>#ask</code>, dll.) untuk dikirim.")
			return nil
		}
	}

	// Cek poin sebelum memproses confession
	points := h.GetUserPoints(ctx, userID)
	settings := h.GetPointsSettings(ctx)
	if points < settings.ConfessCost {
		h.sendToUser(ctx, e, userID, fmt.Sprintf("⚠️ <b>Poin Anda tidak cukup!</b>\n\nUntuk mengirim confession dibutuhkan <b>%d poin</b>, sedangkan poin Anda saat ini hanya <b>%d poin</b>.\n\nDapatkan poin tambahan dengan membalas pesan confession di grup diskusi (tiap balasan Anda yang direspons akan memberi Anda poin) atau hubungi admin.", settings.ConfessCost, points))
		return nil
	}

	// Cek apakah channel target sudah dikonfigurasi
	if h.cfg.ChannelTarget == "" {
		h.sendToUser(ctx, e, userID, "Gagal mengirim: Target channel belum dikonfigurasi di file .env (CHANNEL_TARGET).")
		return nil
	}

	// Resolusi target channel & link join
	inputChannel, joinLink, err := h.resolveChannelTarget(ctx)
	if err != nil {
		log.Printf("Failed to resolve channel target: %v", err)
		h.sendToUser(ctx, e, userID, "Gagal mengirim: Target channel belum terdaftar atau tidak valid. Pastikan bot sudah dimasukkan ke channel sebagai Admin.")
		return nil
	}

	// Cek join channel
	joined, checkErr := h.checkUserJoinedChannel(ctx, inputChannel, userID, uAccessHash)
	if checkErr != nil {
		log.Printf("Failed to check channel membership for user %d: %v", userID, checkErr)
		joined = true
	}

	if !joined {
		btnJoin := markup.URL("Join Channel", joinLink)
		keyboard := markup.InlineKeyboard(markup.Row(btnJoin))

		var userPeer tg.InputPeerClass
		if user, ok := e.Users[userID]; ok {
			userPeer = &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}
		} else {
			userPeer = &tg.InputPeerUser{UserID: userID, AccessHash: uAccessHash}
		}

		_, sendErr := h.senderClient.To(userPeer).Markup(keyboard).StyledText(ctx, html.String(nil, "⚠️ <b>Anda harus bergabung (join) ke channel menfess terlebih dahulu sebelum dapat mengirim confession!</b>\n\nSilakan klik tombol di bawah untuk bergabung, lalu kirim kembali confession Anda setelah join."))
		if sendErr != nil {
			log.Printf("Failed to send join channel requirement: %v", sendErr)
		}
		return nil
	}

	// Deteksi Album (Media Group)
	groupedID, isAlbum = msg.GetGroupedID()
	if isAlbum {
		// Cari apakah draft dengan GroupedID sudah ada
		var existingDraft bson.M
		findErr := db.Drafts.FindOne(ctx, bson.M{"_id": userID, "grouped_id": groupedID}).Decode(&existingDraft)
		if findErr == nil {
			// Jika sudah ada, tambahkan message ID baru
			_, draftErr := db.Drafts.UpdateOne(ctx,
				bson.M{"_id": userID, "grouped_id": groupedID},
				bson.M{"$push": bson.M{"message_ids": msg.ID}},
			)
			logIfErr(draftErr, "Drafts.UpdateOne album append")
			return nil // Tunggu goroutine utama memicu konfirmasi
		}

		// Jika belum ada, buat draft pertama
		_, err = db.Drafts.UpdateOne(ctx,
			bson.M{"_id": userID},
			bson.M{"$set": bson.M{
				"message_ids":      []int{msg.ID},
				"grouped_id":       groupedID,
				"is_album":         true,
				"text":             msg.Message,
				"user_access_hash": uAccessHash,
				"expire_at":        time.Now().Add(1 * time.Hour),
			}},
			options.Update().SetUpsert(true),
		)
		if err != nil {
			log.Printf("Failed to save draft to database: %v", err)
			h.sendToUser(ctx, e, userID, "Terjadi kesalahan internal saat menyimpan draft confession.")
			return nil
		}

		// Tunggu 300ms agar semua item album terkumpul
		// Propagate parent context agar goroutine bisa di-cancel saat shutdown
		go func(ctx context.Context, uID int64, gID int64, eCopy tg.Entities, sender *message.Sender, handlerInst *Handler) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("PANIC in album confirmation goroutine: %v", r)
				}
			}()

			time.Sleep(300 * time.Millisecond)

			var finalDraft bson.M
			dbErr := db.Drafts.FindOne(ctx, bson.M{"_id": uID, "grouped_id": gID}).Decode(&finalDraft)
			if dbErr == nil {
				btnConfirm := markup.Callback("Kirim", []byte("send_confess"))
				btnCancel := markup.Callback("Batal", []byte("cancel_confess"))
				row := markup.Row(btnConfirm, btnCancel)
				keyboard := markup.InlineKeyboard(row)

				var uHash int64
				if user, ok := eCopy.Users[uID]; ok {
					uHash = user.AccessHash
				}
				userPeer := &tg.InputPeerUser{UserID: uID, AccessHash: uHash}

				pts := handlerInst.GetUserPoints(ctx, uID)
				settings := handlerInst.GetPointsSettings(ctx)
				confirmText := fmt.Sprintf("Apakah Anda yakin ingin mengirim album confession ini ke channel?\n\n"+
					"💰 <b>Biaya pengiriman:</b> <b>%d poin</b>\n"+
					"💰 <b>Poin Anda saat ini:</b> <b>%d poin</b>", settings.ConfessCost, pts)
				_, err = sender.To(userPeer).Markup(keyboard).StyledText(ctx, html.String(nil, confirmText))
				if err != nil {
					log.Printf("Failed to send album confirmation keyboard: %v", err)
				}
			}
		}(ctx, userID, groupedID, e, h.senderClient, h)
		return nil
	}

	// Simpan ke database Drafts (Single Message / Teks / Media Tunggal)
	_, err = db.Drafts.UpdateOne(ctx,
		bson.M{"_id": userID},
		bson.M{"$set": bson.M{
			"message_ids":      []int{msg.ID},
			"grouped_id":       0,
			"is_album":         false,
			"text":             msg.Message,
			"user_access_hash": uAccessHash,
			"expire_at":        time.Now().Add(1 * time.Hour),
		}},
		options.Update().SetUpsert(true),
	)
	if err != nil {
		log.Printf("Failed to save draft to database: %v", err)
		h.sendToUser(ctx, e, userID, "Terjadi kesalahan internal saat menyimpan draft confession.")
		return nil
	}

	// Kirim tombol konfirmasi
	btnConfirm := markup.Callback("Kirim", []byte("send_confess"))
	btnCancel := markup.Callback("Batal", []byte("cancel_confess"))
	row := markup.Row(btnConfirm, btnCancel)
	keyboard := markup.InlineKeyboard(row)

	var userPeer tg.InputPeerClass
	if user, ok := e.Users[userID]; ok {
		userPeer = &tg.InputPeerUser{UserID: userID, AccessHash: user.AccessHash}
	} else {
		userPeer = &tg.InputPeerUser{UserID: userID, AccessHash: uAccessHash}
	}

	confirmText := fmt.Sprintf("Apakah Anda yakin ingin mengirim confession ini ke channel?\n\n"+
		"💰 <b>Biaya pengiriman:</b> <b>%d poin</b>\n"+
		"💰 <b>Poin Anda saat ini:</b> <b>%d poin</b>\n\n", settings.ConfessCost, points)
	if msg.Message != "" {
		confirmText += fmt.Sprintf("Pesan Anda:\n\"%s\"", escapeHTML(msg.Message))
	}

	_, err = h.senderClient.To(userPeer).Markup(keyboard).StyledText(ctx, html.String(nil, confirmText))
	if err != nil {
		log.Printf("Failed to send confirmation keyboard: %v", err)
	}

	return nil
}
