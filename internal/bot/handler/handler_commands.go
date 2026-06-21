package handler

import (
	"context"
	"strings"

	"github.com/gotd/td/tg"
)

func (h *Handler) handlePrivateCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64, isUserAdmin bool) (bool, error) {
	// First split the message by spaces to find the command name
	fields := strings.Fields(msg.Message)
	if len(fields) == 0 {
		return false, nil
	}
	cmdName := fields[0]

	// Find in registry
	entry, found := h.commands[cmdName]
	if !found {
		// If it starts with / but not found, send unrecognized command
		if strings.HasPrefix(msg.Message, "/") {
			h.sendToUser(ctx, e, userID, "Command tidak dikenal.")
			return true, nil
		}
		return false, nil
	}

	// Check admin privilege
	if entry.adminOnly && !isUserAdmin {
		h.sendToUser(ctx, e, userID, "Command tidak dikenal.")
		return true, nil
	}

	// Run command
	err := entry.run(ctx, e, msg, userID)
	return true, err
}
