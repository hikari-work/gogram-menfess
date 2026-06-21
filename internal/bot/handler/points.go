package handler

import (
	"context"
	"fmt"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/telegram/message/markup"
	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// GetUserPoints retrieves the point balance of a user, defaulting to 15 points.
func (h *Handler) GetUserPoints(ctx context.Context, userID int64) int32 {
	var userDoc bson.M
	err := db.Users.FindOne(ctx, bson.M{"_id": userID}).Decode(&userDoc)
	if err != nil {
		return 15 // Default starting points
	}
	if pVal, ok := userDoc["points"]; ok {
		return int32FromBSON(pVal)
	}
	return 15 // Default fallback
}

// AddUserPoints adds points to a user.
func (h *Handler) AddUserPoints(ctx context.Context, userID int64, amount int32) (int32, error) {
	_, err := db.Users.UpdateOne(ctx,
		bson.M{"_id": userID},
		bson.M{"$inc": bson.M{"points": amount}},
		options.Update().SetUpsert(true),
	)
	if err != nil {
		return 0, err
	}
	return h.GetUserPoints(ctx, userID), nil
}

// SetUserPoints sets the exact points of a user.
func (h *Handler) SetUserPoints(ctx context.Context, userID int64, points int32) error {
	_, err := db.Users.UpdateOne(ctx,
		bson.M{"_id": userID},
		bson.M{"$set": bson.M{"points": points}},
		options.Update().SetUpsert(true),
	)
	return err
}

// DeductUserPoints deducts points from a user.
func (h *Handler) DeductUserPoints(ctx context.Context, userID int64, amount int32) (int32, error) {
	return h.AddUserPoints(ctx, userID, -amount)
}

type PointsSettings struct {
	ResetConfessionsCount int32 `bson:"reset_confessions_count"`
	ConfessCost           int32 `bson:"confess_cost"`
	ReplyReward           int32 `bson:"reply_reward"`
}

func (h *Handler) GetPointsSettings(ctx context.Context) PointsSettings {
	var settingsDoc bson.M
	err := db.SettingsCol.FindOne(ctx, bson.M{"_id": "points_config"}).Decode(&settingsDoc)
	if err != nil {
		return PointsSettings{
			ResetConfessionsCount: 3,
			ConfessCost:           1,
			ReplyReward:           1,
		}
	}

	res := PointsSettings{
		ResetConfessionsCount: 3,
		ConfessCost:           1,
		ReplyReward:           1,
	}

	if val, ok := settingsDoc["reset_confessions_count"]; ok {
		res.ResetConfessionsCount = int32FromBSON(val)
	}
	if val, ok := settingsDoc["confess_cost"]; ok {
		res.ConfessCost = int32FromBSON(val)
	}
	if val, ok := settingsDoc["reply_reward"]; ok {
		res.ReplyReward = int32FromBSON(val)
	}

	return res
}

func (h *Handler) getSettingsMenu(ctx context.Context, prefixMessage string) (string, tg.ReplyMarkupClass) {
	settings := h.GetPointsSettings(ctx)

	settingsText := fmt.Sprintf("⚙️ <b>Pengaturan Poin & Menfess</b>\n\n"+
		"Konfigurasi saat ini:\n"+
		"• <b>Reset Harian (Menfess gratis):</b> %d kali kirim (setara %+d poin)\n"+
		"• <b>Biaya Kirim Menfess:</b> %d poin\n"+
		"• <b>Bonus Balasan Komentar:</b> %d poin\n\n"+
		"Silakan klik tombol di bawah untuk mengubah nilai masing-masing:",
		settings.ResetConfessionsCount, settings.ResetConfessionsCount*settings.ConfessCost,
		settings.ConfessCost, settings.ReplyReward)

	if prefixMessage != "" {
		settingsText = prefixMessage + "\n\n" + settingsText
	}

	btnReset := markup.Callback("🔄 Ubah Reset Harian", []byte("adm_set_reset"))
	btnCost := markup.Callback("💰 Ubah Biaya Kirim", []byte("adm_set_cost"))
	btnReward := markup.Callback("🎁 Ubah Bonus Balasan", []byte("adm_set_reward"))
	btnBack := markup.Callback("Kembali ke Panel", []byte("adm_panel"))

	keyboard := markup.InlineKeyboard(
		markup.Row(btnReset, btnCost),
		markup.Row(btnReward),
		markup.Row(btnBack),
	)

	return settingsText, keyboard
}

func (h *Handler) getAdminPanel(prefixMessage string) (string, tg.ReplyMarkupClass) {
	adminText := "🛠️ <b>Panel Admin GoGram Menfess</b>\n\n" +
		"Silakan pilih tindakan dari tombol di bawah ini atau gunakan perintah teks manual:\n\n" +
		"<b>Perintah Manual:</b>\n" +
		"• <code>/setpoint &lt;user_id&gt; &lt;jumlah&gt;</code> - Atur poin user\n" +
		"• <code>/addpoint &lt;user_id&gt; &lt;jumlah&gt;</code> - Tambahkan poin ke user\n" +
		"• <code>/cekpoint &lt;user_id&gt;</code> - Cek poin user"

	if prefixMessage != "" {
		adminText = prefixMessage + "\n\n" + adminText
	}

	btnSearch := markup.Callback("🔍 Cari User & Ubah Poin", []byte("adm_search"))
	btnStats := markup.Callback("📊 Statistik Bot", []byte("adm_stats"))
	btnSettings := markup.Callback("⚙️ Pengaturan Poin & Menfess", []byte("adm_settings_menu"))
	keyboard := markup.InlineKeyboard(
		markup.Row(btnSearch),
		markup.Row(btnStats),
		markup.Row(btnSettings),
	)

	return adminText, keyboard
}
