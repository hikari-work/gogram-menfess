package bot

import (
	"context"
	"log"
	"runtime/debug"
	"time"

	"gogram-menfess/internal/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var wibLocation *time.Location

func init() {
	var err error
	wibLocation, err = time.LoadLocation("Asia/Jakarta")
	if err != nil {
		wibLocation = time.FixedZone("WIB", 7*3600) // fallback UTC+7
	}
}

// durationUntil7AM returns time.Duration until the next 07:00 WIB.
func durationUntil7AM() time.Duration {
	now := time.Now().In(wibLocation)
	next7 := time.Date(now.Year(), now.Month(), now.Day(), 7, 0, 0, 0, wibLocation)
	if now.After(next7) {
		// Sudah lewat jam 7, jadwalkan untuk besok
		next7 = next7.Add(24 * time.Hour)
	}
	return next7.Sub(now)
}

func (b *Bot) startDailyPointsScheduler(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC in daily points scheduler: %v\n%s", r, debug.Stack())
		}
	}()

	log.Println("Daily points scheduler started.")

	// Jadwalkan fire pertama tepat/beberapa detik setelah 07:00 WIB
	initialDelay := durationUntil7AM() + 5*time.Second
	log.Printf("Daily points scheduler: next run in %s (at %s WIB)",
		initialDelay.Round(time.Second),
		time.Now().In(wibLocation).Add(initialDelay).Format("15:04:05"))

	firstTimer := time.NewTimer(initialDelay)

	for {
		select {
		case <-ctx.Done():
			firstTimer.Stop()
			log.Println("Daily points scheduler stopped.")
			return
		case <-firstTimer.C:
			b.runDailyPoints(ctx, time.Now().In(wibLocation))

			// Reschedule untuk besok jam 7
			nextDelay := durationUntil7AM() + 5*time.Second
			log.Printf("Daily points scheduler: next run in %s (at %s WIB)",
				nextDelay.Round(time.Second),
				time.Now().In(wibLocation).Add(nextDelay).Format("15:04:05"))
			firstTimer.Reset(nextDelay)
		}
	}
}

func (b *Bot) runDailyPoints(ctx context.Context, now time.Time) {
	todayStr := now.Format("2006-01-02")

	// FindOneAndUpdate atomik: hanya jalankan jika hari ini BELUM diproses.
	// Mencegah double-fire saat restart atau multiple instances.
	var setting bson.M
	upsertErr := db.SettingsCol.FindOneAndUpdate(ctx,
		bson.M{
			"_id":              "points_scheduler",
			"last_added_date": bson.M{"$ne": todayStr},
		},
		bson.M{"$set": bson.M{"last_added_date": todayStr}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After),
	).Decode(&setting)

	if upsertErr != nil {
		log.Printf("Scheduler: already processed today (%s), skipping.", todayStr)
		return
	}

	settings := b.handler.GetPointsSettings(ctx)
	ptsToReset := settings.ResetConfessionsCount * settings.ConfessCost

	log.Printf("Scheduler trigger: Adding %d points (%dx confessions) to all users for %s...",
		ptsToReset, settings.ResetConfessionsCount, todayStr)

	result, err := db.Users.UpdateMany(ctx,
		bson.M{},
		bson.M{"$inc": bson.M{"points": ptsToReset}},
	)

	if err != nil {
		log.Printf("Scheduler error: failed to update user points: %v", err)
	} else {
		log.Printf("Scheduler success: Added points to %d users.", result.ModifiedCount)
	}
}