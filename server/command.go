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
// ExecuteCommand handles execution of /schedule command.
func (p *Plugin) ExecuteCommand(c *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
	rawText := strings.TrimSpace(strings.TrimPrefix(args.Command, "/"+commandTrigger))
	i18n := p.getI18n(args.UserId)

	if rawText == "" {
		// Open interactive dialog when typing /schedule with no arguments
		if err := p.openScheduleDialog(args.TriggerId, args.ChannelId, args.UserId); err != nil {
			errText := fmt.Sprintf("대화상자를 여는 중 오류가 발생했습니다: %v", err)
			if !i18n.isKorean() {
				errText = fmt.Sprintf("Error opening dialog: %v", err)
			}
			return &model.CommandResponse{
				ResponseType: model.CommandResponseTypeEphemeral,
				Text:         errText,
			}, nil
		}
		return &model.CommandResponse{}, nil
	}

	fields := strings.Fields(rawText)
	subCommand := strings.ToLower(fields[0])

	switch subCommand {
	case "help":
		return p.handleHelpCommand(i18n), nil
	case "list":
		return p.handleListCommand(args.UserId, i18n), nil
	case "view":
		if len(fields) < 2 {
			msg := "확인할 예약 ID를 입력해주세요. 예: `/schedule view [예약ID]`"
			if !i18n.isKorean() {
				msg = "Please provide the reservation ID to view. e.g. `/schedule view [ID]`"
			}
			return &model.CommandResponse{
				ResponseType: model.CommandResponseTypeEphemeral,
				Text:         msg,
			}, nil
		}
		return p.handleViewCommand(args.UserId, fields[1], i18n), nil
	case "cancel":
		if len(fields) < 2 {
			return &model.CommandResponse{
				ResponseType: model.CommandResponseTypeEphemeral,
				Text:         i18n.CancelMissingID(),
			}, nil
		}
		return p.handleCancelCommand(args.UserId, fields[1], i18n), nil
	case "send":
		return p.handleSendCommand(args, rawText, i18n), nil
	default:
		msg := fmt.Sprintf("알 수 없는 하위 명령어입니다: `%s`\n도움말을 보려면 `/schedule help`를 입력하세요.", subCommand)
		if !i18n.isKorean() {
			msg = fmt.Sprintf("Unknown subcommand: `%s`\nType `/schedule help` for available commands.", subCommand)
		}
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         msg,
		}, nil
	}
}

// cleanPreview creates a sanitized single-line snippet for table rendering, preventing broken markdown.
func cleanPreview(msg string, maxLen int) string {
	cleaned := strings.ReplaceAll(msg, "```", " ")
	cleaned = strings.ReplaceAll(cleaned, "`", "'")
	cleaned = strings.ReplaceAll(cleaned, "|", "\\|")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\t", " ")

	for strings.Contains(cleaned, "  ") {
		cleaned = strings.ReplaceAll(cleaned, "  ", " ")
	}
	cleaned = strings.TrimSpace(cleaned)

	runes := []rune(cleaned)
	if len(runes) > maxLen {
		return string(runes[:maxLen]) + "..."
	}
	return cleaned
}

func (p *Plugin) handleHelpCommand(i18n *I18n) *model.CommandResponse {
	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         i18n.CommandHelpText(),
	}
}

func (p *Plugin) handleListCommand(userID string, i18n *I18n) *model.CommandResponse {
	posts, err := p.store.GetPostsByUser(userID)
	if err != nil {
		errText := fmt.Sprintf("예약 목록을 가져오는 중 오류가 발생했습니다: %v", err)
		if !i18n.isKorean() {
			errText = fmt.Sprintf("Error retrieving scheduled posts: %v", err)
		}
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         errText,
		}
	}

	if len(posts) == 0 {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         i18n.ListEmpty(),
		}
	}

	var sb strings.Builder
	sb.WriteString(i18n.ListHeader())

	for _, post := range posts {
		msgPreview := cleanPreview(post.Message, 30)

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

	sb.WriteString(i18n.ListFooter())

	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         sb.String(),
	}
}

func (p *Plugin) handleViewCommand(userID, postIDPrefix string, i18n *I18n) *model.CommandResponse {
	userPosts, err := p.store.GetPostsByUser(userID)
	if err != nil {
		errText := fmt.Sprintf("예약 목록 조회 오류: %v", err)
		if !i18n.isKorean() {
			errText = fmt.Sprintf("Error querying scheduled posts: %v", err)
		}
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         errText,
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
			Text:         i18n.CancelNotFound(postIDPrefix),
		}
	}

	targetDisplay := matchedPost.TargetName
	if matchedPost.TargetType == TargetTypeDM {
		if i18n.isKorean() {
			targetDisplay = "@" + targetDisplay + " 님에게 1:1 DM"
		} else {
			targetDisplay = "1:1 DM to @" + targetDisplay
		}
	} else {
		if i18n.isKorean() {
			targetDisplay = "~" + targetDisplay + " 채널"
		} else {
			targetDisplay = "~" + targetDisplay + " channel"
		}
	}

	title := "### :mag: 예약 메시지 상세 확인 (마크다운 미리보기)\n\n"
	if !i18n.isKorean() {
		title = "### :mag: Scheduled Message Details (Markdown Preview)\n\n"
	}

	text := fmt.Sprintf("%s"+
		"- **예약 ID**: `%s`\n"+
		"- **수신 대상**: %s\n"+
		"- **발송 예정 시각**: %s\n"+
		"- **취소 명령어**: `/schedule cancel %s`\n\n"+
		"**[예약된 메시지 본문]**\n\n%s",
		title,
		matchedPost.ID[:8],
		targetDisplay,
		matchedPost.ScheduledTimeFormatted(),
		matchedPost.ID[:8],
		matchedPost.Message,
	)

	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         text,
	}
}

func (p *Plugin) handleCancelCommand(userID, postIDPrefix string, i18n *I18n) *model.CommandResponse {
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
			Text:         i18n.CancelNotFound(postIDPrefix),
		}
	}

	if err := p.store.DeletePost(matchedPost.ID); err != nil {
		errText := fmt.Sprintf(":x: 예약 취소 중 오류가 발생했습니다: %v", err)
		if !i18n.isKorean() {
			errText = fmt.Sprintf(":x: Error cancelling scheduled post: %v", err)
		}
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         errText,
		}
	}

	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         i18n.CancelSuccess(matchedPost.ID[:8]),
	}
}

// Regex patterns for parsing /schedule send command
var (
	sendInRegex = regexp.MustCompile(`(?i)^send\s+(@?[\w\.-]+|~[\w\.-]+)\s+"([^"]+)"\s+in\s+([a-zA-Z0-9]+)$`)
	sendAtRegex = regexp.MustCompile(`(?i)^send\s+(@?[\w\.-]+|~[\w\.-]+)\s+"([^"]+)"\s+at\s+"([^"]+)"$`)
)

func (p *Plugin) handleSendCommand(args *model.CommandArgs, rawText string, i18n *I18n) *model.CommandResponse {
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
				Text:         ":x: " + i18n.ErrInvalidRelativeTime(durationStr),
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
				Text:         ":x: " + i18n.ErrInvalidDateFormat(),
			}
		}
	} else {
		helpMsg := ":x: 커맨드 형식이 올바르지 않습니다.\n" +
			"예시 1: `/schedule send @user \"내용\" in 30m`\n" +
			"예시 2: `/schedule send ~channel \"내용\" at \"2026-09-17 09:00\"`\n" +
			"간편하게 입력하려면 `/schedule` 만 입력하여 팝업 창을 이용하세요."
		if !i18n.isKorean() {
			helpMsg = ":x: Invalid command format.\n" +
				"Example 1: `/schedule send @user \"message\" in 30m`\n" +
				"Example 2: `/schedule send ~channel \"message\" at \"2026-09-17 09:00\"`\n" +
				"Or simply type `/schedule` to use the interactive popup."
		}
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         helpMsg,
		}
	}

	if scheduledTime.Before(time.Now()) {
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         ":x: " + i18n.ErrTimeInPast(),
		}
	}

	// Resolve Target
	targetType, targetID, targetName, err := p.resolveTarget(args.TeamId, args.ChannelId, targetStr)
	if err != nil {
		failPrefix := ":x: 수신 대상 확인 실패: %v"
		if !i18n.isKorean() {
			failPrefix = ":x: Failed to resolve recipient: %v"
		}
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         fmt.Sprintf(failPrefix, err),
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
		saveErr := fmt.Sprintf(":x: 예약 메시지 저장 실패: %v", err)
		if !i18n.isKorean() {
			saveErr = fmt.Sprintf(":x: Failed to save scheduled post: %v", err)
		}
		return &model.CommandResponse{
			ResponseType: model.CommandResponseTypeEphemeral,
			Text:         saveErr,
		}
	}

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

	respText := i18n.DialogSuccessConfirmation(targetDisplay, newPost.ScheduledTimeFormatted(), newPost.ID[:8], messageStr)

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
		if user.DeleteAt != 0 {
			return "", "", "", fmt.Errorf("사용자 '@%s'는 비활성화(deactivated)된 계정입니다", username)
		}
		return TargetTypeDM, user.Id, user.Username, nil
	}

	// Case 3: Channel (~channelname or channelname)
	channelName := strings.TrimPrefix(targetStr, "~")
	channel, appErr := p.API.GetChannelByName(teamID, channelName, false)
	if appErr != nil {
		// Could also be a username without @
		if user, uErr := p.API.GetUserByUsername(channelName); uErr == nil && user != nil {
			if user.DeleteAt != 0 {
				return "", "", "", fmt.Errorf("사용자 '%s'는 비활성화(deactivated)된 계정입니다", channelName)
			}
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
