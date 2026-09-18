package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mattermost/mattermost/server/public/model"
)

// calculateQuickTime calculates target time from quick preset.
func calculateQuickTime(preset string, now time.Time, loc *time.Location) (time.Time, error) {
	if loc == nil {
		loc = time.Local
	}
	nowInLoc := now.In(loc)

	switch preset {
	case "in_10m":
		return now.Add(10 * time.Minute), nil
	case "in_30m":
		return now.Add(30 * time.Minute), nil
	case "in_1h":
		return now.Add(1 * time.Hour), nil
	case "in_2h":
		return now.Add(2 * time.Hour), nil
	case "in_3h":
		return now.Add(3 * time.Hour), nil
	case "tomorrow_0900":
		tomorrow := nowInLoc.AddDate(0, 0, 1)
		target := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 9, 0, 0, 0, loc)
		return target, nil
	case "tomorrow_1300":
		tomorrow := nowInLoc.AddDate(0, 0, 1)
		target := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 13, 0, 0, 0, loc)
		return target, nil
	case "next_mon_0900":
		daysUntilMon := (int(time.Monday) - int(nowInLoc.Weekday()) + 7) % 7
		if daysUntilMon == 0 {
			daysUntilMon = 7
		}
		nextMon := nowInLoc.AddDate(0, 0, daysUntilMon)
		target := time.Date(nextMon.Year(), nextMon.Month(), nextMon.Day(), 9, 0, 0, 0, loc)
		return target, nil
	default:
		return time.Time{}, fmt.Errorf("알 수 없는 프리셋입니다: %s", preset)
	}
}

// openScheduleDialog opens the interactive modal dialog for scheduling a post.
func (p *Plugin) openScheduleDialog(triggerID, channelID, userID string) error {
	i18n := p.getI18n(userID)
	opts := i18n.QuickTimeOptions()

	quickTimeOptions := []*model.PostActionOptions{
		{Text: opts["in_10m"], Value: "in_10m"},
		{Text: opts["in_30m"], Value: "in_30m"},
		{Text: opts["in_1h"], Value: "in_1h"},
		{Text: opts["in_2h"], Value: "in_2h"},
		{Text: opts["in_3h"], Value: "in_3h"},
		{Text: opts["tomorrow_0900"], Value: "tomorrow_0900"},
		{Text: opts["tomorrow_1300"], Value: "tomorrow_1300"},
		{Text: opts["next_mon_0900"], Value: "next_mon_0900"},
		{Text: opts["custom"], Value: "custom"},
	}

	dialog := model.OpenDialogRequest{
		TriggerId: triggerID,
		URL:       fmt.Sprintf("/plugins/%s/dialog/submit", manifest.Id),
		Dialog: model.Dialog{
			Title:            i18n.DialogTitle(),
			IntroductionText: i18n.DialogIntro(),
			SubmitLabel:      i18n.DialogSubmitLabel(),
			Elements: []model.DialogElement{
				{
					DisplayName: i18n.TargetUserDisplayName(),
					Name:        "target_user",
					Type:        "select",
					DataSource:  "users",
					Placeholder: i18n.TargetUserPlaceholder(),
					HelpText:    i18n.TargetUserHelpText(),
					Optional:    true,
				},
				{
					DisplayName: i18n.TargetChannelDisplayName(),
					Name:        "target_channel",
					Type:        "select",
					DataSource:  "channels",
					Placeholder: i18n.TargetChannelPlaceholder(),
					HelpText:    i18n.TargetChannelHelpText(),
					Optional:    true,
				},
				{
					DisplayName: i18n.QuickTimeDisplayName(),
					Name:        "quick_time",
					Type:        "select",
					Default:     "in_30m",
					Options:     quickTimeOptions,
					HelpText:    i18n.QuickTimeHelpText(),
					Optional:    false,
				},
				{
					DisplayName: i18n.CustomTimeDisplayName(),
					Name:        "custom_time",
					Type:        "text",
					Placeholder: i18n.CustomTimePlaceholder(),
					HelpText:    i18n.CustomTimeHelpText(),
					Optional:    true,
				},
				{
					DisplayName: i18n.MessageDisplayName(),
					Name:        "message",
					Type:        "textarea",
					Placeholder: i18n.MessagePlaceholder(),
					HelpText:    i18n.MessageHelpText(),
					Optional:    false,
				},
			},
		},
	}

	appErr := p.API.OpenInteractiveDialog(dialog)
	if appErr != nil {
		return fmt.Errorf("failed to open interactive dialog: %v", appErr)
	}

	return nil
}

// handleDialogSubmit processes the submission of interactive dialog.
func (p *Plugin) handleDialogSubmit(w http.ResponseWriter, r *http.Request) {
	var req model.SubmitDialogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		p.API.LogError(fmt.Sprintf("Failed to decode dialog request: %v", err))
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	i18n := p.getI18n(req.UserId)

	targetUser, _ := req.Submission["target_user"].(string)
	targetChannel, _ := req.Submission["target_channel"].(string)
	quickTime, _ := req.Submission["quick_time"].(string)
	customTime, _ := req.Submission["custom_time"].(string)
	messageRaw, _ := req.Submission["message"].(string)

	targetUser = strings.TrimSpace(targetUser)
	targetChannel = strings.TrimSpace(targetChannel)
	quickTime = strings.TrimSpace(quickTime)
	customTime = strings.TrimSpace(customTime)
	messageRaw = strings.TrimSpace(messageRaw)

	errorsResp := &model.SubmitDialogResponse{
		Errors: make(map[string]string),
	}

	if messageRaw == "" {
		errorsResp.Errors["message"] = i18n.ErrMessageEmpty()
	}

	// 1. Resolve Target
	var targetType, targetID, targetName string
	if targetUser != "" && targetChannel != "" {
		errorsResp.Errors["target_user"] = i18n.ErrTargetConflict()
		errorsResp.Errors["target_channel"] = i18n.ErrTargetConflict()
	} else if targetUser != "" {
		user, appErr := p.API.GetUser(targetUser)
		if appErr != nil || user == nil {
			errorsResp.Errors["target_user"] = i18n.ErrUserNotFound()
		} else if user.DeleteAt != 0 {
			errorsResp.Errors["target_user"] = i18n.ErrUserDeactivated()
		} else {
			targetType = TargetTypeDM
			targetID = user.Id
			targetName = user.Username
		}
	} else if targetChannel != "" {
		channel, appErr := p.API.GetChannel(targetChannel)
		if appErr != nil || channel == nil {
			errorsResp.Errors["target_channel"] = i18n.ErrChannelNotFound()
		} else {
			targetType = TargetTypeChannel
			targetID = channel.Id
			targetName = channel.Name
		}
	} else {
		// Default to current channel
		channel, appErr := p.API.GetChannel(req.ChannelId)
		if appErr != nil || channel == nil {
			errorsResp.Errors["target_channel"] = i18n.ErrCurrentChannelFailed()
		} else {
			targetType = TargetTypeChannel
			targetID = channel.Id
			targetName = channel.Name
		}
	}

	// 2. Resolve Scheduled Time
	loc := p.getUserLocation(req.UserId)
	var scheduledTime time.Time

	if customTime != "" {
		// Custom time takes precedence if explicitly provided
		timeLow := strings.ToLower(customTime)
		if strings.HasPrefix(timeLow, "in ") {
			durStr := strings.TrimSpace(strings.TrimPrefix(timeLow, "in "))
			dur, err := time.ParseDuration(durStr)
			if err != nil {
				errorsResp.Errors["custom_time"] = i18n.ErrInvalidRelativeTime(durStr)
			} else {
				scheduledTime = time.Now().Add(dur)
			}
		} else {
			var pErr error
			scheduledTime, pErr = time.ParseInLocation("2006-01-02 15:04", customTime, loc)
			if pErr != nil {
				scheduledTime, pErr = time.ParseInLocation("2006-01-02 15:04:05", customTime, loc)
			}
			if pErr != nil {
				errorsResp.Errors["custom_time"] = i18n.ErrInvalidDateFormat()
			}
		}
	} else if quickTime == "custom" {
		errorsResp.Errors["custom_time"] = i18n.ErrCustomTimeEmpty()
	} else if quickTime != "" {
		var qErr error
		scheduledTime, qErr = calculateQuickTime(quickTime, time.Now(), loc)
		if qErr != nil {
			errorsResp.Errors["quick_time"] = qErr.Error()
		}
	} else {
		errorsResp.Errors["quick_time"] = i18n.QuickTimeHelpText()
	}

	if scheduledTime.IsZero() == false && scheduledTime.Before(time.Now()) {
		if customTime != "" {
			errorsResp.Errors["custom_time"] = i18n.ErrTimeInPast()
		} else {
			errorsResp.Errors["quick_time"] = i18n.ErrTimeInPast()
		}
	}

	// If there are validation errors, return them to the dialog
	if len(errorsResp.Errors) > 0 {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(errorsResp)
		return
	}

	creator, _ := p.API.GetUser(req.UserId)
	var creatorUsername string
	if creator != nil {
		creatorUsername = creator.Username
	}

	newPost := &ScheduledPost{
		ID:              uuid.New().String(),
		CreatorID:       req.UserId,
		CreatorUsername: creatorUsername,
		TargetType:      targetType,
		TargetID:        targetID,
		TargetName:      targetName,
		Message:         messageRaw,
		ScheduledAt:     scheduledTime.Unix(),
		CreatedAt:       time.Now().Unix(),
		Status:          StatusPending,
	}

	if err := p.store.SavePost(newPost); err != nil {
		errorsResp.Errors["message"] = fmt.Sprintf("저장 실패: %v", err)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(errorsResp)
		return
	}

	// Success response: empty JSON
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(model.SubmitDialogResponse{})

	// Send an ephemeral notification to user confirming reservation
	targetDisplay := targetName
	if targetType == TargetTypeDM {
		if i18n.isKorean() {
			targetDisplay = "@" + targetName + " 님에게 1:1 DM"
		} else {
			targetDisplay = "1:1 DM to @" + targetName
		}
	} else {
		if i18n.isKorean() {
			targetDisplay = "~" + targetName + " 채널"
		} else {
			targetDisplay = "~" + targetName + " channel"
		}
	}

	confirmMsg := i18n.DialogSuccessConfirmation(targetDisplay, newPost.ScheduledTimeFormatted(), newPost.ID[:8], messageRaw)

	_ = p.API.SendEphemeralPost(req.UserId, &model.Post{
		ChannelId: req.ChannelId,
		Message:   confirmMsg,
	})
}
