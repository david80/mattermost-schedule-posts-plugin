package main

import (
	"fmt"
	"strings"
)

// I18n holds translation strings for Korean and English.
type I18n struct {
	locale string
}

func (p *Plugin) getI18n(userID string) *I18n {
	locale := "ko"
	if user, appErr := p.API.GetUser(userID); appErr == nil && user != nil {
		if !strings.HasPrefix(strings.ToLower(user.Locale), "ko") && user.Locale != "" {
			locale = "en"
		}
	}
	return &I18n{locale: locale}
}

func (i *I18n) isKorean() bool {
	return strings.HasPrefix(strings.ToLower(i.locale), "ko")
}

// Dialog translations
func (i *I18n) DialogTitle() string {
	if i.isKorean() {
		return "메시지 예약 발송"
	}
	return "Schedule a Message"
}

func (i *I18n) DialogIntro() string {
	if i.isKorean() {
		return "채널 또는 동료(1:1 DM)에게 지정된 시간에 메시지를 예약 발송합니다.\n수신 대상을 선택하지 않으면 현재 대화방으로 발송됩니다."
	}
	return "Schedule a message to a channel or colleague (1:1 DM) at a specific time.\nIf no target is selected, it will be sent to the current conversation."
}

func (i *I18n) DialogSubmitLabel() string {
	if i.isKorean() {
		return "예약 등록"
	}
	return "Schedule"
}

func (i *I18n) TargetUserDisplayName() string {
	if i.isKorean() {
		return "수신 동료 (1:1 DM - 자동완성 검색)"
	}
	return "Recipient Colleague (1:1 DM - Autocomplete)"
}

func (i *I18n) TargetUserPlaceholder() string {
	if i.isKorean() {
		return "동료 이름을 검색하여 선택하세요 (@사용자)"
	}
	return "Search colleague name (@username)"
}

func (i *I18n) TargetUserHelpText() string {
	if i.isKorean() {
		return "특정 동료에게 1:1 DM으로 예약 발송할 때 선택하세요 (비활성 계정 제외). 비워두면 채널로 발송됩니다."
	}
	return "Select to send as a 1:1 DM (deactivated accounts excluded). Leave blank to send to a channel."
}

func (i *I18n) TargetChannelDisplayName() string {
	if i.isKorean() {
		return "수신 채널 (~채널 - 자동완성 검색)"
	}
	return "Recipient Channel (~channel - Autocomplete)"
}

func (i *I18n) TargetChannelPlaceholder() string {
	if i.isKorean() {
		return "채널을 검색하여 선택하세요 (~채널)"
	}
	return "Search channel name (~channel)"
}

func (i *I18n) TargetChannelHelpText() string {
	if i.isKorean() {
		return "특정 채널에 발송하려면 선택하세요. 둘 다 비워두면 현재 대화방으로 발송됩니다."
	}
	return "Select to send to a specific channel. Leave blank to send to current conversation."
}

func (i *I18n) QuickTimeDisplayName() string {
	if i.isKorean() {
		return "발송 시각 빠른 선택"
	}
	return "Quick Time Preset"
}

func (i *I18n) QuickTimeHelpText() string {
	if i.isKorean() {
		return "자주 사용하는 발송 시각을 클릭 한 번으로 간편하게 선택하세요."
	}
	return "Select a delivery time with a single click."
}

func (i *I18n) QuickTimeOptions() map[string]string {
	if i.isKorean() {
		return map[string]string{
			"in_10m":        "10분 후",
			"in_30m":        "30분 후 (기본값)",
			"in_1h":         "1시간 후",
			"in_2h":         "2시간 후",
			"in_3h":         "3시간 후",
			"tomorrow_0900": "내일 오전 09:00",
			"tomorrow_1300": "내일 오후 01:00",
			"next_mon_0900": "다음 주 월요일 오전 09:00",
			"custom":        "직접 입력 (아래 입력창 사용)",
		}
	}
	return map[string]string{
		"in_10m":        "10 minutes later",
		"in_30m":        "30 minutes later (Default)",
		"in_1h":         "1 hour later",
		"in_2h":         "2 hours later",
		"in_3h":         "3 hours later",
		"tomorrow_0900": "Tomorrow at 09:00 AM",
		"tomorrow_1300": "Tomorrow at 01:00 PM",
		"next_mon_0900": "Next Monday at 09:00 AM",
		"custom":        "Custom (Use input field below)",
	}
}

func (i *I18n) CustomTimeDisplayName() string {
	if i.isKorean() {
		return "직접 시각 지정 (선택 사항)"
	}
	return "Custom Time (Optional)"
}

func (i *I18n) CustomTimePlaceholder() string {
	return "2026-09-18 17:30 or in 45m"
}

func (i *I18n) CustomTimeHelpText() string {
	if i.isKorean() {
		return "빠른 선택에서 '직접 입력'을 골랐거나, 특정 날짜/시각을 지정하고 싶을 때 입력하세요."
	}
	return "Fill in if 'Custom' is selected above or if you want to specify an exact date/time."
}

func (i *I18n) MessageDisplayName() string {
	if i.isKorean() {
		return "메시지 내용 (마크다운 지원)"
	}
	return "Message Content (Markdown Supported)"
}

func (i *I18n) MessagePlaceholder() string {
	if i.isKorean() {
		return "예약 발송할 내용을 입력하세요.\n**굵게**, *기울임*, `코드`, [링크](url), @멘션, :smile: 지원"
	}
	return "Enter message to schedule.\n**bold**, *italic*, `code`, [link](url), @mentions, :smile: supported"
}

func (i *I18n) MessageHelpText() string {
	if i.isKorean() {
		return "메터모스트 마크다운 서식이 완벽히 지원됩니다. (굵게: **텍스트**, 링크: [제목](URL), 인용: > 내용, 코드: `코드`)"
	}
	return "Mattermost markdown syntax is fully supported. (**bold**, [title](url), > quote, `code`, etc.)"
}

// Error & Validation messages
func (i *I18n) ErrTargetConflict() string {
	if i.isKorean() {
		return "수신 동료와 수신 채널 중 하나만 선택해주세요."
	}
	return "Please select either a colleague or a channel, not both."
}

func (i *I18n) ErrUserNotFound() string {
	if i.isKorean() {
		return "사용자 정보를 찾을 수 없습니다."
	}
	return "User information could not be found."
}

func (i *I18n) ErrUserDeactivated() string {
	if i.isKorean() {
		return "선택한 사용자는 비활성화(deactivated)된 계정입니다."
	}
	return "The selected user account is deactivated."
}

func (i *I18n) ErrChannelNotFound() string {
	if i.isKorean() {
		return "채널 정보를 찾을 수 없습니다."
	}
	return "Channel information could not be found."
}

func (i *I18n) ErrCurrentChannelFailed() string {
	if i.isKorean() {
		return "현재 채널 정보를 확인할 수 없습니다."
	}
	return "Could not retrieve current channel information."
}

func (i *I18n) ErrMessageEmpty() string {
	if i.isKorean() {
		return "메시지 내용을 입력해주세요."
	}
	return "Please enter the message content."
}

func (i *I18n) ErrCustomTimeEmpty() string {
	if i.isKorean() {
		return "직접 입력란에 발송 시각을 입력해주세요 (예: 2026-09-18 15:00 또는 in 30m)."
	}
	return "Please enter the delivery time in the input field (e.g. 2026-09-18 15:00 or in 30m)."
}

func (i *I18n) ErrTimeInPast() string {
	if i.isKorean() {
		return "예약 시각은 현재 시각 이후여야 합니다."
	}
	return "Scheduled time must be in the future."
}

func (i *I18n) ErrInvalidRelativeTime(durStr string) string {
	if i.isKorean() {
		return fmt.Sprintf("올바르지 않은 상대 시간 형식입니다: %s (예: in 30m, in 2h)", durStr)
	}
	return fmt.Sprintf("Invalid relative time format: %s (e.g. in 30m, in 2h)", durStr)
}

func (i *I18n) ErrInvalidDateFormat() string {
	if i.isKorean() {
		return "날짜 형식 오류: '2026-09-18 15:00' 또는 'in 30m' 형태로 입력하세요."
	}
	return "Invalid date format: Please use 'YYYY-MM-DD HH:MM' or 'in 30m'."
}

func (i *I18n) DialogSuccessConfirmation(targetDisplay, timeFormatted, postID, message string) string {
	if i.isKorean() {
		return fmt.Sprintf(":white_check_mark: **대화상자를 통한 메시지 예약이 완료되었습니다!**\n\n"+
			"- **수신 대상**: %s\n"+
			"- **발송 예정 시각**: %s\n"+
			"- **예약 ID**: `%s` (취소: `/schedule cancel %s`)\n\n"+
			"**[예약된 메시지 내용]**\n%s",
			targetDisplay, timeFormatted, postID, postID, message)
	}
	return fmt.Sprintf(":white_check_mark: **Message scheduled successfully!**\n\n"+
		"- **Recipient**: %s\n"+
		"- **Scheduled At**: %s\n"+
		"- **Reservation ID**: `%s` (Cancel: `/schedule cancel %s`)\n\n"+
		"**[Scheduled Message]**\n%s",
		targetDisplay, timeFormatted, postID, postID, message)
}

func (i *I18n) ScheduledPostHeader(creatorUsername string) string {
	if i.isKorean() {
		if creatorUsername != "" {
			return fmt.Sprintf(":alarm_clock: *[@%s 님의 예약 발송]*", creatorUsername)
		}
		return ":alarm_clock: *[예약 발송]*"
	}
	if creatorUsername != "" {
		return fmt.Sprintf(":alarm_clock: *[Scheduled post by @%s]*", creatorUsername)
	}
	return ":alarm_clock: *[Scheduled Post]*"
}

// Command translations
func (i *I18n) CommandHelpText() string {
	if i.isKorean() {
		return `### :alarm_clock: 예약 메시지 플러그인 도움말

**사용 가능한 명령어:**
- ` + "`/schedule`" + ` : 편리한 대화상자(팝업)를 열어 메시지를 예약합니다.
- ` + "`/schedule send <대상> \"<메시지>\" in <상대시간>`" + ` : 일정 시간 뒤 발송 예약
  - 예: ` + "`/schedule send @hong \"회의자료 부탁드립니다\" in 30m`" + ` (30분 후 @hong 님에게 DM)
  - 예: ` + "`/schedule send ~town-square \"점검 안내\" in 2h`" + ` (2시간 후 town-square 채널에 발송)
  - 예: ` + "`/schedule send here \"리마인더\" in 10m`" + ` (10분 후 현재 대화방에 발송)
- ` + "`/schedule send <대상> \"<메시지>\" at \"YYYY-MM-DD HH:MM\"`" + ` : 지정 시각에 발송 예약
  - 예: ` + "`/schedule send @charlie \"생일 축하합니다!\" at \"2026-09-17 09:00\"`" + `
- ` + "`/schedule list`" + ` : 내가 예약한 메시지 목록 확인
- ` + "`/schedule view <ID>`" + ` : 예약 메시지의 전체 내용(마크다운 서식 포함) 상세 조회
- ` + "`/schedule cancel <ID>`" + ` : 예약 취소
`
	}
	return `### :alarm_clock: Scheduled Posts Plugin Help

**Available Commands:**
- ` + "`/schedule`" + ` : Open interactive dialog to schedule a message.
- ` + "`/schedule send <target> \"<message>\" in <duration>`" + ` : Schedule after a duration
  - e.g.: ` + "`/schedule send @hong \"Meeting notes please\" in 30m`" + ` (DM to @hong in 30m)
  - e.g.: ` + "`/schedule send ~town-square \"Maintenance alert\" in 2h`" + ` (Post to town-square in 2h)
  - e.g.: ` + "`/schedule send here \"Reminder\" in 10m`" + ` (Post to current channel in 10m)
- ` + "`/schedule send <target> \"<message>\" at \"YYYY-MM-DD HH:MM\"`" + ` : Schedule at specific time
  - e.g.: ` + "`/schedule send @charlie \"Happy birthday!\" at \"2026-09-17 09:00\"`" + `
- ` + "`/schedule list`" + ` : View your scheduled messages
- ` + "`/schedule view <ID>`" + ` : View full content and markdown preview of a scheduled message
- ` + "`/schedule cancel <ID>`" + ` : Cancel a scheduled message
`
}

func (i *I18n) ListEmpty() string {
	if i.isKorean() {
		return ":information_source: 현재 예약된 메시지가 없습니다."
	}
	return ":information_source: You have no scheduled messages."
}

func (i *I18n) ListHeader() string {
	if i.isKorean() {
		return "### :clipboard: 내 예약 메시지 목록\n\n| 예약 ID | 수신 대상 | 발송 예정 시각 | 메시지 미리보기 | 취소 |\n| :--- | :--- | :--- | :--- | :--- |\n"
	}
	return "### :clipboard: Your Scheduled Messages\n\n| Reservation ID | Recipient | Scheduled Time | Message Preview | Action |\n| :--- | :--- | :--- | :--- | :--- |\n"
}

func (i *I18n) ListFooter() string {
	if i.isKorean() {
		return "\n:bulb: 마크다운 서식이 포함된 메시지 전체 내용은 `/schedule view [예약ID]` 로 확인할 수 있습니다.\n"
	}
	return "\n:bulb: To view full content with markdown formatting, run `/schedule view [ID]`.\n"
}

func (i *I18n) CancelMissingID() string {
	if i.isKorean() {
		return "취소할 예약 ID를 입력해주세요. 예: `/schedule cancel [예약ID]`"
	}
	return "Please provide the reservation ID to cancel. e.g. `/schedule cancel [ID]`"
}

func (i *I18n) CancelNotFound(idPrefix string) string {
	if i.isKorean() {
		return fmt.Sprintf(":x: ID가 `%s`로 시작하는 본인의 예약 메시지를 찾을 수 없습니다.", idPrefix)
	}
	return fmt.Sprintf(":x: Could not find scheduled message starting with ID `%s`.", idPrefix)
}

func (i *I18n) CancelSuccess(idPrefix string) string {
	if i.isKorean() {
		return fmt.Sprintf(":white_check_mark: 예약 ID `%s`의 발송이 성공적으로 취소되었습니다.", idPrefix)
	}
	return fmt.Sprintf(":white_check_mark: Scheduled message `%s` has been cancelled.", idPrefix)
}

