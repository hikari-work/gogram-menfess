package handler

func (h *Handler) registerCommands() {
	h.commands["/start"] = commandEntry{adminOnly: false, exactMatch: true, run: h.handleStartCommand}
	h.commands["/ping"] = commandEntry{adminOnly: false, exactMatch: true, run: h.handlePingCommand}
	h.commands["/help"] = commandEntry{adminOnly: false, exactMatch: true, run: h.handleHelpCommand}
	h.commands["/status"] = commandEntry{adminOnly: false, exactMatch: true, run: h.handleStatusCommand}
	h.commands["/admin"] = commandEntry{adminOnly: true, exactMatch: true, run: h.handleAdminCommand}
	h.commands["/setpoint"] = commandEntry{adminOnly: true, exactMatch: false, run: h.handleSetPointCommand}
	h.commands["/addpoint"] = commandEntry{adminOnly: true, exactMatch: false, run: h.handleAddPointCommand}
	h.commands["/cekpoint"] = commandEntry{adminOnly: true, exactMatch: false, run: h.handleCekPointCommand}
	h.commands["/broadcast"] = commandEntry{adminOnly: true, exactMatch: true, run: h.handleBroadcastCommand}
}
