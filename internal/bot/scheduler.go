package bot

import (
	"context"
	"log"
	"time"

	"gogram-menfess/internal/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (b *Bot) startDailyPointsScheduler(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	log.Println("Daily points scheduler started.")

	for {
		select {
		case <-ctx.Done():
			log.Println("Daily points scheduler stopped.")
			return
		case <-ticker.C:
			// Dapatkan waktu lokal Asia/Jakarta (WIB)
			loc, errLoc := time.LoadLocation("Asia/Jakarta")
			var localNow time.Time
			if errLoc == nil {
				localNow = time.Now().In(loc)
			} else {
				localNow = time.Now()
			}

			// Cek apakah jam menunjukkan pukul 07:00 pagi WIB
			if localNow.Hour() == 7 {
				todayStr := localNow.Format("2006-01-02")

				// Periksa di DB apakah hari ini sudah ditambahkan
				var setting bson.M
				err := db.SettingsCol.FindOne(ctx, bson.M{"_id": "points_scheduler"}).Decode(&setting)
				
				alreadyDone := false
				if err == nil {
					if lastDate, ok := setting["last_added_date"].(string); ok && lastDate == todayStr {
						alreadyDone = true
					}
				}

				if !alreadyDone {
					settings := b.handler.GetPointsSettings(ctx)
					ptsToReset := settings.ResetConfessionsCount * settings.ConfessCost

					log.Printf("Scheduler trigger: Adding %d points (%dx confessions) to all users for %s...", ptsToReset, settings.ResetConfessionsCount, todayStr)
					
					// Tambah poin harian ke semua user
					result, err := db.Users.UpdateMany(ctx,
						bson.M{},
						bson.M{"$inc": bson.M{"points": ptsToReset}},
					)
					
					if err != nil {
						log.Printf("Scheduler error: failed to update user points: %v", err)
					} else {
						log.Printf("Scheduler success: Added points to %d users.", result.ModifiedCount)
						
						// Tandai hari ini sudah sukses di DB settings
						_, errSet := db.SettingsCol.UpdateOne(ctx,
							bson.M{"_id": "points_scheduler"},
							bson.M{"$set": bson.M{"last_added_date": todayStr}},
							options.Update().SetUpsert(true),
						)
						if errSet != nil {
							log.Printf("Scheduler error: failed to update points_scheduler setting: %v", errSet)
						}
					}
				}
			}
		}
	}
}
