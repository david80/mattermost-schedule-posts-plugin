package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestScheduledPostSerialization(t *testing.T) {
	post := &ScheduledPost{
		ID:              "test-id-1234",
		CreatorID:       "user-1",
		CreatorUsername: "hong",
		TargetType:      TargetTypeDM,
		TargetID:        "user-2",
		TargetName:      "charlie",
		Message:         "내일 3시 회의 준비 부탁드립니다.",
		ScheduledAt:     1789456789,
		CreatedAt:       1789450000,
		Status:          StatusPending,
	}

	data, err := json.Marshal(post)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var decoded ScheduledPost
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if decoded.ID != post.ID {
		t.Errorf("expected ID %s, got %s", post.ID, decoded.ID)
	}
	if decoded.TargetType != TargetTypeDM {
		t.Errorf("expected TargetType %s, got %s", TargetTypeDM, decoded.TargetType)
	}
	if decoded.ScheduledAt != post.ScheduledAt {
		t.Errorf("expected ScheduledAt %d, got %d", post.ScheduledAt, decoded.ScheduledAt)
	}
}

func TestScheduledPostFormattedTime(t *testing.T) {
	// 2026-09-17 15:30:00 UTC
	fixedTime := time.Date(2026, 9, 17, 15, 30, 0, 0, time.UTC)
	post := &ScheduledPost{
		ScheduledAt: fixedTime.Unix(),
	}

	formatted := post.ScheduledTimeFormatted()
	if formatted == "" {
		t.Error("expected non-empty formatted time string")
	}
}

func TestCommandRegexParsing(t *testing.T) {
	tests := []struct {
		input       string
		matchType   string // "in" or "at"
		expectedWho string
		expectedMsg string
		expectedVal string
	}{
		{
			input:       `send @hong "내일 회의자료 부탁해요" in 30m`,
			matchType:   "in",
			expectedWho: "@hong",
			expectedMsg: "내일 회의자료 부탁해요",
			expectedVal: "30m",
		},
		{
			input:       `send ~town-square "서버 점검 안내" in 2h`,
			matchType:   "in",
			expectedWho: "~town-square",
			expectedMsg: "서버 점검 안내",
			expectedVal: "2h",
		},
		{
			input:       `send @charlie "생일 축하해요!" at "2026-09-17 09:00"`,
			matchType:   "at",
			expectedWho: "@charlie",
			expectedMsg: "생일 축하해요!",
			expectedVal: "2026-09-17 09:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if tt.matchType == "in" {
				matches := sendInRegex.FindStringSubmatch(tt.input)
				if len(matches) != 4 {
					t.Fatalf("expected 4 matches for sendInRegex, got %d", len(matches))
				}
				if matches[1] != tt.expectedWho {
					t.Errorf("target mismatch: got %s, want %s", matches[1], tt.expectedWho)
				}
				if matches[2] != tt.expectedMsg {
					t.Errorf("msg mismatch: got %s, want %s", matches[2], tt.expectedMsg)
				}
				if matches[3] != tt.expectedVal {
					t.Errorf("val mismatch: got %s, want %s", matches[3], tt.expectedVal)
				}
			} else if tt.matchType == "at" {
				matches := sendAtRegex.FindStringSubmatch(tt.input)
				if len(matches) != 4 {
					t.Fatalf("expected 4 matches for sendAtRegex, got %d", len(matches))
				}
				if matches[1] != tt.expectedWho {
					t.Errorf("target mismatch: got %s, want %s", matches[1], tt.expectedWho)
				}
				if matches[2] != tt.expectedMsg {
					t.Errorf("msg mismatch: got %s, want %s", matches[2], tt.expectedMsg)
				}
				if matches[3] != tt.expectedVal {
					t.Errorf("val mismatch: got %s, want %s", matches[3], tt.expectedVal)
				}
			}
		})
	}
}

func TestCalculateQuickTime(t *testing.T) {
	loc := time.FixedZone("KST", 9*3600)
	now := time.Date(2026, 9, 18, 14, 0, 0, 0, loc) // Friday 14:00

	t.Run("in_10m", func(t *testing.T) {
		got, err := calculateQuickTime("in_10m", now, loc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := now.Add(10 * time.Minute)
		if !got.Equal(expected) {
			t.Errorf("expected %v, got %v", expected, got)
		}
	})

	t.Run("in_30m", func(t *testing.T) {
		got, err := calculateQuickTime("in_30m", now, loc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := now.Add(30 * time.Minute)
		if !got.Equal(expected) {
			t.Errorf("expected %v, got %v", expected, got)
		}
	})

	t.Run("in_1h", func(t *testing.T) {
		got, err := calculateQuickTime("in_1h", now, loc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := now.Add(1 * time.Hour)
		if !got.Equal(expected) {
			t.Errorf("expected %v, got %v", expected, got)
		}
	})

	t.Run("tomorrow_0900", func(t *testing.T) {
		got, err := calculateQuickTime("tomorrow_0900", now, loc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := time.Date(2026, 9, 19, 9, 0, 0, 0, loc)
		if !got.Equal(expected) {
			t.Errorf("expected %v, got %v", expected, got)
		}
	})

	t.Run("next_mon_0900", func(t *testing.T) {
		got, err := calculateQuickTime("next_mon_0900", now, loc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// 2026-09-18 is Friday. Next Monday is 2026-09-21.
		expected := time.Date(2026, 9, 21, 9, 0, 0, 0, loc)
		if !got.Equal(expected) {
			t.Errorf("expected %v, got %v", expected, got)
		}
	})

	t.Run("invalid_preset", func(t *testing.T) {
		_, err := calculateQuickTime("invalid", now, loc)
		if err == nil {
			t.Error("expected error for invalid preset, got nil")
		}
	})
}

func TestI18nTranslations(t *testing.T) {
	ko := &I18n{locale: "ko"}
	en := &I18n{locale: "en"}

	if ko.DialogTitle() != "메시지 예약 발송" {
		t.Errorf("expected Korean dialog title, got %s", ko.DialogTitle())
	}
	if en.DialogTitle() != "Schedule a Message" {
		t.Errorf("expected English dialog title, got %s", en.DialogTitle())
	}

	if ko.ErrUserDeactivated() != "선택한 사용자는 비활성화(deactivated)된 계정입니다." {
		t.Errorf("unexpected Korean deactivated message: %s", ko.ErrUserDeactivated())
	}
	if en.ErrUserDeactivated() != "The selected user account is deactivated." {
		t.Errorf("unexpected English deactivated message: %s", en.ErrUserDeactivated())
	}

	optsKo := ko.QuickTimeOptions()
	optsEn := en.QuickTimeOptions()
	if optsKo["in_30m"] != "30분 후 (기본값)" {
		t.Errorf("unexpected Korean quick time option: %s", optsKo["in_30m"])
	}
	if optsEn["in_30m"] != "30 minutes later (Default)" {
		t.Errorf("unexpected English quick time option: %s", optsEn["in_30m"])
	}
}

func TestCleanPreview(t *testing.T) {
	tests := []struct {
		input    string
		maxLen   int
		expected string
	}{
		{
			input:    "일반 텍스트 메시지입니다.",
			maxLen:   30,
			expected: "일반 텍스트 메시지입니다.",
		},
		{
			input:    "줄바꿈이\n포함된\r\n메시지\t테스트",
			maxLen:   30,
			expected: "줄바꿈이 포함된 메시지 테스트",
		},
		{
			input:    "```go\nfunc main() {}\n```",
			maxLen:   30,
			expected: "go func main() {}",
		},
		{
			input:    "파이프|기호와 `백틱`이 들어간 메시지",
			maxLen:   40,
			expected: "파이프\\|기호와 '백틱'이 들어간 메시지",
		},
		{
			input:    "매우매우매우매우매우매우매우 긴 메시지입니다. 이 텍스트는 잘려야 합니다.",
			maxLen:   10,
			expected: "매우매우매우매우매우...",
		},
	}

	for _, tt := range tests {
		got := cleanPreview(tt.input, tt.maxLen)
		if got != tt.expected {
			t.Errorf("cleanPreview(%q, %d) = %q; want %q", tt.input, tt.maxLen, got, tt.expected)
		}
	}
}


