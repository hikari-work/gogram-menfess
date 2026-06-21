package handler

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"
)

func (h *Handler) handleStartCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	points := h.GetUserPoints(ctx, userID)
	settings := h.GetPointsSettings(ctx)
	msgText := fmt.Sprintf("Halo! Bot telah aktif dan siap melayani Anda. 🤫\n\n"+
		"💰 <b>Poin Anda:</b> <b>%d poin</b>\n\n"+
		"• Mengirim confession membutuhkan <b>%d poin</b>.\n"+
		"• Setiap kali ada orang lain yang membalas confession Anda di grup diskusi, Anda akan mendapatkan bonus <b>%d poin</b>.\n\n"+
		"Kirim pesan confession Anda di sini (bisa berupa Teks, Media, atau Album), dan bot akan meminta konfirmasi sebelum mengirimkannya ke channel target.",
		points, settings.ConfessCost, settings.ReplyReward)
	h.sendToUser(ctx, e, userID, msgText)
	return nil
}
