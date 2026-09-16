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
