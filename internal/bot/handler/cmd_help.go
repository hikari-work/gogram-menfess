package handler

import (
	"context"

	"github.com/gotd/td/tg"
)

func (h *Handler) handleHelpCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	helpText := "📖 <b>Panduan Penggunaan Bot</b>\n\n" +
		"GoGram Menfess adalah bot confession / menfess anonim yang mengirim pesan Anda langsung ke channel target.\n\n" +
		"<b>Perintah Pengguna:</b>\n" +
		"• <code>/start</code> - Memulai bot dan menampilkan info poin confession Anda\n" +
		"• <code>/status</code> - Menampilkan profil info, saldo koin, statistik harian, dan kode top-up Anda\n" +
		"• <code>/ping</code> - Cek status keaktifan respon bot\n" +
		"• <code>/help</code> - Menampilkan menu panduan bantuan ini\n\n" +
		"<b>Cara Mengirim Confession:</b>\n" +
		"1. Cukup ketik dan kirimkan teks, media (foto/video), atau album (media group) confession Anda langsung ke chat bot ini.\n" +
		"2. Pastikan pesan confession Anda menyertakan setidaknya satu hashtag (misal: <code>#menfess</code>, <code>#ask</code>).\n" +
		"3. Bot akan menampilkan tombol konfirmasi. Klik <b>Kirim</b> untuk mempublikasikan confession Anda secara anonim ke channel target, atau <b>Batal</b> untuk membatalkan draft."

	if h.isAdmin(userID) {
		helpText += "\n\n<b>Perintah Admin:</b>\n" +
			"• <code>/admin</code> - Membuka Panel Admin\n" +
			"• <code>/cekpoint &lt;user_id&gt;</code> - Cek poin user\n" +
			"• <code>/setpoint &lt;user_id&gt; &lt;jumlah&gt;</code> - Set poin user\n" +
			"• <code>/addpoint &lt;user_id&gt; &lt;jumlah&gt;</code> - Tambah poin user\n" +
			"• <code>/broadcast</code> - Kirim siaran (balas/reply pesan target dengan command ini)"
	}

	h.sendToUser(ctx, e, userID, helpText)
	return nil
}
