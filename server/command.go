package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

const (
	commandTrigger = "schedule"
)

func (p *Plugin) registerCommand() error {
	cmd := &model.Command{
		Trigger:          commandTrigger,
		AutoComplete:     true,
		AutoCompleteDesc: "메시지를 지정된 시간에 예약 발송합니다 (채널 및 1:1 DM 지원)",
		AutoCompleteHint: "[send | list | cancel | help]",
		DisplayName:      "Scheduled Posts",
		Description:      "Schedule messages to channels or direct messages",
	}

	return p.API.RegisterCommand(cmd)
}

// ExecuteCommand handles execution of /schedule command.
func (p *Plugin) ExecuteCommand(c *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
	rawText := strings.TrimSpace(strings.TrimPrefix(args.Command, "/"+commandTrigger))

	if rawText == "" {
		// Open interactive dialog when typing /schedule with no arguments
		if err := p.openScheduleDialog(args.TriggerId, args.ChannelId); err != nil {
			return &model.CommandResponse{
				ResponseType: model.CommandResponseTypeEphemeral,
				Text:         fmt.Sprintf("대화상자를 여는 중 오류가 발생했습니다: %v", err),
			}, nil
		}
		return &model.CommandResponse{}, nil
	}

	fields := strings.Fields(rawText)
	subCommand := strings.ToLower(fields[0])

	switch subCommand {
	case "help":
		return p.handleHelpCommand(), nil
	case "list":
		return p.handleListCommand(args.UserId), nil
	case "cancel":
		if len(fields) < 2 {
			return &model.CommandResponse{
				ResponseType: model.CommandResponseTypeEphemeral,
				Text:         "취소할 예약 ID를 입력해주세요. 예: `/schedule cancel [예약ID]`",
			}, nil
		}
		return p.handleCancelCommand(args.UserId, fields[1]), nil
	case "send":
		return p.handleSendCommand(args, rawText), nil
	default:
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         fmt.Sprintf("알 수 없는 하위 명령어입니다: `%s`\n도움말을 보려면 `/schedule help`를 입력하세요.", subCommand),
		}, nil
	}
}

func (p *Plugin) handleHelpCommand() *model.CommandResponse {
	text := `### :alarm_clock: 예약 메시지 플러그인 도움말

**사용 가능한 명령어:**
- ` + "`/schedule`" + ` : 편리한 대화상자(팝업)를 열어 메시지를 예약합니다.
- ` + "`/schedule send <대상> \"<메시지>\" in <상대시간>`" + ` : 일정 시간 뒤 발송 예약
  - 예: ` + "`/schedule send @hong \"회의자료 부탁드립니다\" in 30m`" + ` (30분 후 @hong 님에게 DM)
  - 예: ` + "`/schedule send ~town-square \"점검 안내\" in 2h`" + ` (2시간 후 town-square 채널에 발송)
  - 예: ` + "`/schedule send here \"리마인더\" in 10m`" + ` (10분 후 현재 대화방에 발송)
- ` + "`/schedule send <대상> \"<메시지>\" at \"YYYY-MM-DD HH:MM\"`" + ` : 지정 시각에 발송 예약
  - 예: ` + "`/schedule send @charlie \"생일 축하합니다!\" at \"2026-09-17 09:00\"`" + `
- ` + "`/schedule list`" + ` : 내가 예약한 메시지 목록 확인
- ` + "`/schedule cancel <ID>`" + ` : 예약 취소
`
	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         text,
	}
}

func (p *Plugin) handleListCommand(userID string) *model.CommandResponse {
	posts, err := p.store.GetPostsByUser(userID)
	if err != nil {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         fmt.Sprintf("예약 목록을 가져오는 중 오류가 발생했습니다: %v", err),
		}
	}

	if len(posts) == 0 {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         ":information_source: 현재 예약된 메시지가 없습니다.",
		}
	}

	var sb strings.Builder
	sb.WriteString("### :clipboard: 내 예약 메시지 목록\n\n")
	sb.WriteString("| 예약 ID | 수신 대상 | 발송 예정 시각 | 메시지 내용 | 취소 |\n")
	sb.WriteString("| :--- | :--- | :--- | :--- | :--- |\n")

	for _, post := range posts {
		msgPreview := post.Message
		if len([]rune(msgPreview)) > 30 {
			msgPreview = string([]rune(msgPreview)[:30]) + "..."
		}
		// Escape pipe characters in markdown table
		msgPreview = strings.ReplaceAll(msgPreview, "|", "\\|")
		msgPreview = strings.ReplaceAll(msgPreview, "\n", " ")

		targetDisplay := post.TargetName
		if post.TargetType == TargetTypeDM {
			targetDisplay = "@" + targetDisplay
		} else {
			targetDisplay = "~" + targetDisplay
		}

		cancelCmd := fmt.Sprintf("`/schedule cancel %s`", post.ID)
		sb.WriteString(fmt.Sprintf("| `%s` | %s | %s | %s | %s |\n",
			post.ID[:8], targetDisplay, post.ScheduledTimeFormatted(), msgPreview, cancelCmd))
	}

	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         sb.String(),
	}
}

func (p *Plugin) handleCancelCommand(userID, postIDPrefix string) *model.CommandResponse {
	userPosts, err := p.store.GetPostsByUser(userID)
	if err != nil {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         fmt.Sprintf("예약 목록 조회 오류: %v", err),
		}
	}

	var matchedPost *ScheduledPost
	for _, post := range userPosts {
		if strings.HasPrefix(post.ID, postIDPrefix) {
			matchedPost = post
			break
		}
	}

	if matchedPost == nil {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         fmt.Sprintf(":x: ID가 `%s`로 시작하는 본인의 예약 메시지를 찾을 수 없습니다.", postIDPrefix),
		}
	}

	if err := p.store.DeletePost(matchedPost.ID); err != nil {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         fmt.Sprintf(":x: 예약 취소 중 오류가 발생했습니다: %v", err),
		}
	}

	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         fmt.Sprintf(":white_check_mark: 예약 ID `%s`의 발송이 성공적으로 취소되었습니다.", matchedPost.ID[:8]),
	}
}

// Regex patterns for parsing /schedule send command
var (
	sendInRegex = regexp.MustCompile(`(?i)^send\s+(@?[\w\.-]+|~[\w\.-]+)\s+"([^"]+)"\s+in\s+([a-zA-Z0-9]+)$`)
	sendAtRegex = regexp.MustCompile(`(?i)^send\s+(@?[\w\.-]+|~[\w\.-]+)\s+"([^"]+)"\s+at\s+"([^"]+)"$`)
)

func (p *Plugin) handleSendCommand(args *model.CommandArgs, rawText string) *model.CommandResponse {
	var targetStr, messageStr string
	var scheduledTime time.Time

	// Try "in <duration>" format
	if matches := sendInRegex.FindStringSubmatch(rawText); len(matches) == 4 {
		targetStr = matches[1]
		messageStr = matches[2]
		durationStr := matches[3]

		dur, err := time.ParseDuration(durationStr)
		if err != nil {
			return &model.CommandResponse{
				ResponseType: model.CommandResponseTypeEphemeral,
				Text:         fmt.Sprintf(":x: 잘못된 시간 단위입니다: `%s` (예: `10m`, `1h`, `2h30m`)", durationStr),
			}
		}
		scheduledTime = time.Now().Add(dur)
	} else if matches := sendAtRegex.FindStringSubmatch(rawText); len(matches) == 4 {
		targetStr = matches[1]
		messageStr = matches[2]
		atTimeStr := matches[3]

		// Resolve user timezone if available
		loc := p.getUserLocation(args.UserId)
		var parseErr error
		scheduledTime, parseErr = time.ParseInLocation("2006-01-02 15:04", atTimeStr, loc)
		if parseErr != nil {
			scheduledTime, parseErr = time.ParseInLocation("2006-01-02 15:04:05", atTimeStr, loc)
		}
		if parseErr != nil {
			return &model.CommandResponse{
				ResponseType: model.CommandResponseTypeEphemeral,
				Text:         fmt.Sprintf(":x: 날짜 형식이 올바르지 않습니다: `%s` (예: `2026-09-17 14:30`)", atTimeStr),
			}
		}
	} else {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text: ":x: 커맨드 형식이 올바르지 않습니다.\n" +
				"예시 1: `/schedule send @user \"내용\" in 30m`\n" +
				"예시 2: `/schedule send ~channel \"내용\" at \"2026-09-17 09:00\"`\n" +
				"간편하게 입력하려면 `/schedule` 만 입력하여 팝업 창을 이용하세요.",
		}
	}

	if scheduledTime.Before(time.Now()) {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         ":x: 예약 시간은 현재 시각 이후여야 합니다.",
		}
	}

	// Resolve Target
	targetType, targetID, targetName, err := p.resolveTarget(args.TeamId, args.ChannelId, targetStr)
	if err != nil {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         fmt.Sprintf(":x: 수신 대상 확인 실패: %v", err),
		}
	}

	creator, appErr := p.API.GetUser(args.UserId)
	var creatorUsername string
	if appErr == nil && creator != nil {
		creatorUsername = creator.Username
	}

	newPost := &ScheduledPost{
		ID:              uuid.New().String(),
		CreatorID:       args.UserId,
		CreatorUsername: creatorUsername,
		TargetType:      targetType,
		TargetID:        targetID,
		TargetName:      targetName,
		Message:         messageStr,
		ScheduledAt:     scheduledTime.Unix(),
		CreatedAt:       time.Now().Unix(),
		Status:          StatusPending,
	}

	if err := p.store.SavePost(newPost); err != nil {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         fmt.Sprintf(":x: 예약 메시지 저장 실패: %v", err),
		}
	}

	targetDisplay := targetName
	if targetType == TargetTypeDM {
		targetDisplay = "@" + targetName + " 님에게 1:1 DM"
	} else {
		targetDisplay = "~" + targetName + " 채널"
	}

	respText := fmt.Sprintf(":white_check_mark: **메시지가 예약되었습니다!**\n"+
		"- **수신 대상**: %s\n"+
		"- **발송 예정 시각**: %s\n"+
		"- **메시지 내용**: %s\n"+
		"- **예약 ID**: `%s` (취소: `/schedule cancel %s`)",
		targetDisplay,
		newPost.ScheduledTimeFormatted(),
		messageStr,
		newPost.ID[:8],
		newPost.ID[:8],
	)

	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         respText,
	}
}

// resolveTarget determines whether target is DM or Channel and returns IDs.
func (p *Plugin) resolveTarget(teamID, currentChannelID, targetStr string) (string, string, string, error) {
	targetStr = strings.TrimSpace(targetStr)

	// Case 1: Current channel ("here")
	if targetStr == "here" || targetStr == "" {
		ch, appErr := p.API.GetChannel(currentChannelID)
		if appErr != nil {
			return "", "", "", fmt.Errorf("현재 채널 조회 실패: %v", appErr)
		}
		return TargetTypeChannel, ch.Id, ch.Name, nil
	}

	// Case 2: Direct message (@username)
	if strings.HasPrefix(targetStr, "@") {
		username := strings.TrimPrefix(targetStr, "@")
		user, appErr := p.API.GetUserByUsername(username)
		if appErr != nil {
			return "", "", "", fmt.Errorf("사용자 '@%s'를 찾을 수 없습니다: %v", username, appErr)
		}
		return TargetTypeDM, user.Id, user.Username, nil
	}

	// Case 3: Channel (~channelname or channelname)
	channelName := strings.TrimPrefix(targetStr, "~")
	channel, appErr := p.API.GetChannelByName(teamID, channelName, false)
	if appErr != nil {
		// Could also be a username without @
		if user, uErr := p.API.GetUserByUsername(channelName); uErr == nil && user != nil {
			return TargetTypeDM, user.Id, user.Username, nil
		}
		return "", "", "", fmt.Errorf("채널 또는 사용자 '%s'를 찾을 수 없습니다: %v", channelName, appErr)
	}

	return TargetTypeChannel, channel.Id, channel.Name, nil
}

// getUserLocation attempts to retrieve user timezone or defaults to local.
func (p *Plugin) getUserLocation(userID string) *time.Location {
	user, appErr := p.API.GetUser(userID)
	if appErr == nil && user != nil {
		if tz, ok := user.Timezone["manualTimezone"]; ok && tz != "" {
			if loc, err := time.LoadLocation(tz); err == nil {
				return loc
			}
		}
		if tz, ok := user.Timezone["automaticTimezone"]; ok && tz != "" {
			if loc, err := time.LoadLocation(tz); err == nil {
				return loc
			}
		}
	}
	// Default to Asia/Seoul if loadable, otherwise Local
	if loc, err := time.LoadLocation("Asia/Seoul"); err == nil {
		return loc
	}
	return time.Local
}
