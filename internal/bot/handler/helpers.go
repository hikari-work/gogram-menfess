package handler

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gotd/td/telegram/message/entity"
	"github.com/gotd/td/telegram/message/html"
	"github.com/gotd/td/telegram/message/styling"
	"github.com/gotd/td/tg"
)

func (h *Handler) parseHTML(htmlText string) (string, []tg.MessageEntityClass) {
	builder := &entity.Builder{}
	_ = styling.Perform(builder, html.String(nil, htmlText))
	return builder.Complete()
}

func (h *Handler) editMessageHTML(ctx context.Context, peer tg.InputPeerClass, msgID int, htmlText string, markup tg.ReplyMarkupClass) error {
	msgText, entities := h.parseHTML(htmlText)
	req := &tg.MessagesEditMessageRequest{
		Peer: peer,
		ID:   msgID,
	}
	req.SetMessage(msgText)
	if markup != nil {
		req.SetReplyMarkup(markup)
	}
	if len(entities) > 0 {
		req.SetEntities(entities)
	}
	_, err := h.client.API().MessagesEditMessage(ctx, req)
	return err
}

func (h *Handler) sendToUser(ctx context.Context, e tg.Entities, userID int64, text string) {
	var accessHash int64
	if user, ok := e.Users[userID]; ok {
		accessHash = user.AccessHash
	}
	userPeer := &tg.InputPeerUser{UserID: userID, AccessHash: accessHash}
	_, sendErr := h.senderClient.To(userPeer).StyledText(ctx, html.String(nil, text))
	logIfErr(sendErr, "sendToUser")
}

func (h *Handler) isAdmin(userID int64) bool {
	for _, id := range h.cfg.OwnerIDs {
		if id == userID {
			return true
		}
	}
	return false
}

func int32FromBSON(v interface{}) int32 {
	switch val := v.(type) {
	case int32:
		return val
	case int64:
		return int32(val)
	case int:
		return int32(val)
	case float64:
		return int32(val)
	}
	return 0
}

func int64FromBSON(v interface{}) int64 {
	switch val := v.(type) {
	case int64:
		return val
	case int32:
		return int64(val)
	case int:
		return int64(val)
	case float64:
		return int64(val)
	}
	return 0
}

func getMessageID(updatesClass tg.UpdatesClass) int {
	switch u := updatesClass.(type) {
	case *tg.Updates:
		for _, update := range u.Updates {
			switch upd := update.(type) {
			case *tg.UpdateNewMessage:
				if msg, ok := upd.Message.(*tg.Message); ok {
					return msg.ID
				}
			case *tg.UpdateNewChannelMessage:
				if msg, ok := upd.Message.(*tg.Message); ok {
					return msg.ID
				}
			}
		}
	case *tg.UpdateShortSentMessage:
		return u.ID
	case *tg.UpdateShortMessage:
		return u.ID
	case *tg.UpdateShortChatMessage:
		return u.ID
	}
	return 0
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

func formatIndonesianDateTime(t time.Time) string {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err == nil {
		t = t.In(loc)
	}

	days := []string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	months := []string{
		"", // 1-indexed
		"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}

	dayName := days[t.Weekday()]
	monthName := months[t.Month()]

	return fmt.Sprintf("%s, %d %s %d, Jam %02d:%02d",
		dayName,
		t.Day(),
		monthName,
		t.Year(),
		t.Hour(),
		t.Minute(),
	)
}

// logIfErr logs non-critical errors that don't warrant aborting the request.
// Replaces silent `_, _ =` patterns so failures are at least visible in logs.
func logIfErr(err error, context string) {
	if err != nil {
		log.Printf("Non-critical error [%s]: %v", context, err)
	}
}
