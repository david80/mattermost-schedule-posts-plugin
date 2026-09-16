package main

import (
	"fmt"
	"net/http"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

var manifest = model.Manifest{
	Id:      "com.mattermost.scheduled-posts",
	Name:    "Scheduled Posts Plugin",
	Version: "0.1.0",
}

// Plugin implements the Mattermost plugin interface.
type Plugin struct {
	plugin.MattermostPlugin

	store     *Store
	scheduler *Scheduler
	botUserID string
}

// OnActivate is invoked when the plugin is activated.
func (p *Plugin) OnActivate() error {
	p.store = NewStore(p)
	p.scheduler = NewScheduler(p)

	// Ensure bot user exists for the plugin
	bot := &model.Bot{
		Username:    "scheduled-posts",
		DisplayName: "예약 발송 봇",
		Description: "예약된 메시지를 지정된 시간에 발송하는 봇 계정입니다.",
	}
	botUserID, appErr := p.API.EnsureBotUser(bot)
	if appErr != nil {
		p.API.LogWarn(fmt.Sprintf("Failed to ensure bot user: %v", appErr))
	} else {
		p.botUserID = botUserID
	}

	// Register slash command
	if err := p.registerCommand(); err != nil {
		return fmt.Errorf("failed to register command: %v", err)
	}

	// Start background scheduler worker
	p.scheduler.Start()
	p.API.LogInfo("Scheduled Posts plugin activated successfully.")

	return nil
}

// OnDeactivate is invoked when the plugin is deactivated.
func (p *Plugin) OnDeactivate() error {
	if p.scheduler != nil {
		p.scheduler.Stop()
	}
	p.API.LogInfo("Scheduled Posts plugin deactivated.")
	return nil
}

// ServeHTTP handles HTTP requests targeted at this plugin.
func (p *Plugin) ServeHTTP(c *plugin.Context, w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/dialog/submit":
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p.handleDialogSubmit(w, r)
	default:
		http.NotFound(w, r)
	}
}
