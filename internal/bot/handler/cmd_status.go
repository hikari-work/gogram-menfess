package handler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gogram-menfess/internal/db"

	"github.com/gotd/td/tg"
	"go.mongodb.org/mongo-driver/bson"
)

func (h *Handler) handleStatusCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	var userDoc bson.M
	errDb := db.Users.FindOne(ctx, bson.M{"_id": userID}).Decode(&userDoc)

	var firstName, lastName string
	if errDb == nil && userDoc != nil {
		if fn, ok := userDoc["first_name"].(string); ok {
			firstName = fn
		}
		if ln, ok := userDoc["last_name"].(string); ok {
			lastName = ln
		}
	}
	if firstName == "" && lastName == "" {
		if uObj, ok := e.Users[userID]; ok {
			firstName = uObj.FirstName
			lastName = uObj.LastName
		}
	}
	name := strings.TrimSpace(firstName + " " + lastName)
	if name == "" {
		if errDb == nil && userDoc != nil {
			if un, ok := userDoc["username"].(string); ok && un != "" {
				name = un
			}
		}
	}
	if name == "" {
		if uObj, ok := e.Users[userID]; ok && uObj.Username != "" {
			name = uObj.Username
		}
	}
	if name == "" {
		name = "User"
	}

	statusStr := "member"
	if h.isAdmin(userID) {
		statusStr = "admin"
	}

	saldo := h.GetUserPoints(ctx, userID)
	settings := h.GetPointsSettings(ctx)
	dailyLimit := settings.ResetConfessionsCount

	loc, errLoc := time.LoadLocation("Asia/Jakarta")
	if errLoc != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	today07 := time.Date(now.Year(), now.Month(), now.Day(), 7, 0, 0, 0, loc)

	var lastReset time.Time
	if now.Before(today07) {
		lastReset = today07.AddDate(0, 0, -1)
	} else {
		lastReset = today07
	}

	dailyCount, _ := db.Posts.CountDocuments(ctx, bson.M{
		"sender_id":  userID,
		"created_at": bson.M{"$gte": lastReset},
	})

	totalCount, _ := db.Posts.CountDocuments(ctx, bson.M{
		"sender_id": userID,
	})

	var createdAt time.Time
	if errDb == nil && userDoc != nil {
		if val, ok := userDoc["created_at"]; ok && val != nil {
			if t, ok := val.(time.Time); ok {
				createdAt = t
			}
		}
	}
	if createdAt.IsZero() {
		createdAt = time.Now()
		_, upErr := db.Users.UpdateOne(ctx, bson.M{"_id": userID}, bson.M{"$set": bson.M{"created_at": createdAt}}); logIfErr(upErr, "Users.UpdateOne created_at")
	}
	joinedStr := formatIndonesianDateTime(createdAt)

	statusText := fmt.Sprintf("<b>User Info:</b>\n"+
		" • Nama : %s\n"+
		" • User ID : <code>%d</code>\n"+
		" • Status : %s\n\n"+
		"<b>User Stats:</b>\n"+
		" • Saldo : %d coin\n"+
		" • Menfess Harian : %d/%d\n"+
		" • Semua Menfess : %d\n"+
		" • Bergabung : %s\n\n"+
		"Code Top Up : <code>fwb %d</code>",
		escapeHTML(name),
		userID,
		statusStr,
		saldo,
		dailyCount,
		dailyLimit,
		totalCount,
		joinedStr,
		userID,
	)

	h.sendToUser(ctx, e, userID, statusText)
	return nil
}
