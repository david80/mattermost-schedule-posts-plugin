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

// openScheduleDialog opens the interactive modal dialog for scheduling a post.
func (p *Plugin) openScheduleDialog(triggerID, channelID string) error {
	dialog := model.OpenDialogRequest{
		TriggerId: triggerID,
		URL:       fmt.Sprintf("/plugins/%s/dialog/submit", manifest.Id),
		Dialog: model.Dialog{
			Title:            "메시지 예약 발송",
			IntroductionText: "채널 또는 동료(1:1 DM)에게 지정된 시간에 메시지를 예약 발송합니다.",
			SubmitLabel:      "예약 등록",
			Elements: []model.DialogElement{
				{
					DisplayName: "수신 대상 (@사용자명 또는 ~채널명)",
					Name:        "target",
					Type:        "text",
					Placeholder: "@username (1:1 DM) 또는 ~channel 또는 here",
					HelpText:    "특정 동료에게 보내려면 @사용자명, 현재 채널에 보내려면 here 또는 채널명을 입력하세요.",
					Default:     "here",
					Optional:    false,
				},
				{
					DisplayName: "발송 시각 (절대시각 또는 상대시간)",
					Name:        "time",
					Type:        "text",
					Placeholder: "2026-09-17 15:00 또는 in 30m, in 1h",
					HelpText:    "지정 시각(YYYY-MM-DD HH:MM) 또는 상대 시간(in 10m, in 1h 등)을 입력하세요.",
					Optional:    false,
				},
				{
					DisplayName: "메시지 내용",
					Name:        "message",
					Type:        "textarea",
					Placeholder: "예약 발송할 내용을 입력하세요.",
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

	targetRaw, _ := req.Submission["target"].(string)
	timeRaw, _ := req.Submission["time"].(string)
	messageRaw, _ := req.Submission["message"].(string)

	targetRaw = strings.TrimSpace(targetRaw)
	timeRaw = strings.TrimSpace(timeRaw)
	messageRaw = strings.TrimSpace(messageRaw)

	errorsResp := &model.SubmitDialogResponse{
		Errors: make(map[string]string),
	}

	if targetRaw == "" {
		errorsResp.Errors["target"] = "수신 대상을 입력해주세요."
	}
	if timeRaw == "" {
		errorsResp.Errors["time"] = "발송 시간을 입력해주세요."
	}
	if messageRaw == "" {
		errorsResp.Errors["message"] = "메시지 내용을 입력해주세요."
	}

	var scheduledTime time.Time
	if timeRaw != "" {
		// Try parsing "in <duration>"
		timeLow := strings.ToLower(timeRaw)
		if strings.HasPrefix(timeLow, "in ") {
			durStr := strings.TrimSpace(strings.TrimPrefix(timeLow, "in "))
			dur, err := time.ParseDuration(durStr)
			if err != nil {
				errorsResp.Errors["time"] = fmt.Sprintf("올바르지 않은 상대 시간 형식입니다: %s (예: in 30m, in 2h)", durStr)
			} else {
				scheduledTime = time.Now().Add(dur)
			}
		} else {
			loc := p.getUserLocation(req.UserId)
			var pErr error
			scheduledTime, pErr = time.ParseInLocation("2006-01-02 15:04", timeRaw, loc)
			if pErr != nil {
				scheduledTime, pErr = time.ParseInLocation("2006-01-02 15:04:05", timeRaw, loc)
			}
			if pErr != nil {
				errorsResp.Errors["time"] = "날짜 형식 오류: '2026-09-17 15:00' 또는 'in 30m' 형태로 입력하세요."
			}
		}

		if errorsResp.Errors["time"] == "" && scheduledTime.Before(time.Now()) {
			errorsResp.Errors["time"] = "예약 시각은 현재 시각 이후여야 합니다."
		}
	}

	// If there are validation errors, return them to the dialog
	if len(errorsResp.Errors) > 0 {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(errorsResp)
		return
	}

	// Resolve target
	targetType, targetID, targetName, err := p.resolveTarget(req.TeamId, req.ChannelId, targetRaw)
	if err != nil {
		errorsResp.Errors["target"] = err.Error()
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
		targetDisplay = "@" + targetName + " 님에게 1:1 DM"
	} else {
		targetDisplay = "~" + targetName + " 채널"
	}

	confirmMsg := fmt.Sprintf(":white_check_mark: **대화상자를 통한 메시지 예약이 완료되었습니다!**\n"+
		"- **수신 대상**: %s\n"+
		"- **발송 예정 시각**: %s\n"+
		"- **메시지 내용**: %s\n"+
		"- **예약 ID**: `%s` (취소: `/schedule cancel %s`)",
		targetDisplay,
		newPost.ScheduledTimeFormatted(),
		messageRaw,
		newPost.ID[:8],
		newPost.ID[:8],
	)

	_ = p.API.SendEphemeralPost(req.UserId, &model.Post{
		ChannelId: req.ChannelId,
		Message:   confirmMsg,
	})
}
