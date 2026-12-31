package tui

import "context"

func (u *UI) openQuickActions() {
	u.overlay = &overlay{
		title: "Quick actions",
		items: []string{
			"Agent skills · reusable workflows",
			"Team workspace · collaborative work",
			"Models · choose the active provider model",
			"Agent roles · choose a specialist role",
			"Settings · configure AGY",
			"Permissions · choose the tool approval mode",
			"Scheduled tasks · create and manage automation",
			"Working-tree diff · review file changes",
			"System prompts · choose a prompt profile",
			"Help · keyboard controls and feature guide",
		},
		values: []string{"skills", "teamwork", "models", "agents", "settings", "permissions", "schedule", "diff", "prompts", "help"},
		kind:   "quick-actions",
		footer: "Enter open · type / to filter · Esc close",
	}
	if u.lineMode {
		u.clearPrompt()
		u.renderLineOverlay()
	} else {
		u.render()
	}
}

func (u *UI) selectQuickAction(index int, ctx context.Context) {
	if u.overlay == nil || index < 0 || index >= len(u.overlay.values) {
		return
	}
	action := u.overlay.values[index]
	u.overlay = nil
	switch action {
	case "skills":
		u.command("/skills", ctx)
	case "teamwork":
		u.notifyMessage("info", "Enter a task with /teamwork <task> from the prompt.")
	case "models":
		u.fetchModels(ctx)
	case "agents":
		u.fetchAgents()
	case "settings":
		u.openSettings()
	case "permissions":
		if u.agent == nil {
			u.notifyMessage("error", "agent is not available")
			return
		}
		u.overlay = &overlay{
			title:  "Permissions",
			items:  append([]string(nil), permissionModeNames...),
			kind:   "permissions",
			footer: "Enter apply · Esc close",
			index:  permissionIndex(u.agent.ApprovalMode()),
		}
	case "schedule":
		u.openSchedulerHome()
	case "diff":
		u.showDiff()
	case "prompts":
		u.fetchSystemPrompts()
	case "help":
		u.openHelp()
	default:
		u.notifyMessage("error", "unknown quick action")
	}
}
