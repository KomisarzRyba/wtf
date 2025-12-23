package parsing

import (
	"testing"
	"time"

	"github.com/KomisarzRyba/wtf/internal/events"
)

var parser = NewJSONParser()

type testCase struct {
	name        string
	line        []byte
	assertEvent func(t *testing.T, e events.Event)
}

func TestParseLine(t *testing.T) {
	tests := []testCase{
		{
			name: "empty line",
			line: []byte(""),
			assertEvent: func(t *testing.T, e events.Event) {
				if len(e.Fields) != 0 {
					t.Errorf("expected no fields, got %v", e.Fields)
				}
				if e.Message != "" {
					t.Errorf("expected empty message, got %q", e.Message)
				}
			},
		},
		{
			name: "invalid JSON",
			line: []byte("{invalid json}"),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.ParseErr == nil {
					t.Errorf("expected parse error, got nil")
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.ParseLine(tt.line)
			tt.assertEvent(t, got)
		})
	}
}

func TestParseTimestamp(t *testing.T) {
	tests := []testCase{
		{
			name: "timestamp RFC3339",
			line: []byte(`{"timestamp":"2024-01-02T15:04:05Z","message":"test event"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				expectedTime, _ := time.Parse(time.RFC3339, "2024-01-02T15:04:05Z")
				if !e.Timestamp.Equal(expectedTime) {
					t.Errorf("expected timestamp %v, got %v", expectedTime, e.Timestamp)
				}
			},
		},
		{
			name: "timestamp UnixDate",
			line: []byte(`{"time":"Mon Jan  2 15:04:05 MST 2006","message":"test event"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				expectedTime, _ := time.Parse(time.UnixDate, "Mon Jan  2 15:04:05 MST 2006")
				if !e.Timestamp.Equal(expectedTime) {
					t.Errorf("expected timestamp %v, got %v", expectedTime, e.Timestamp)
				}
			},
		},
		{
			name: "timestamp missing",
			line: []byte(`{"message":"test event without timestamp"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if !e.Timestamp.IsZero() {
					t.Errorf("expected zero timestamp, got %v", e.Timestamp)
				}
			},
		},
		{
			name: "timestamp invalid",
			line: []byte(
				`{"ts":"invalid-timestamp","message":"test event with invalid timestamp"}`,
			),
			assertEvent: func(t *testing.T, e events.Event) {
				if !e.Timestamp.IsZero() {
					t.Errorf("expected zero timestamp for invalid input, got %v", e.Timestamp)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.ParseLine(tt.line)
			tt.assertEvent(t, got)
		})
	}
}

func TestParseLevel(t *testing.T) {
	tests := []testCase{
		{
			name: "level uppercase",
			line: []byte(`{"level":"DEBUG"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.Level != events.LevelDebug {
					t.Errorf("expected level DEBUG, got %v", e.Level)
				}
			},
		},
		{
			name: "level lowercase",
			line: []byte(`{"level":"error"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.Level != events.LevelError {
					t.Errorf("expected level INFO, got %v", e.Level)
				}
			},
		},
		{
			name: "level mixed case",
			line: []byte(`{"level":"WaRn"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.Level != events.LevelWarn {
					t.Errorf("expected level WARN, got %v", e.Level)
				}
			},
		},
		{
			name: "level missing",
			line: []byte(`{"message":"no level field"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.Level != events.LevelInfo {
					t.Errorf("expected default level INFO, got %v", e.Level)
				}
			},
		},
		{
			name: "level invalid",
			line: []byte(`{"level":123}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.Level != events.LevelInfo {
					t.Errorf("expected default level INFO for invalid input, got %v", e.Level)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.ParseLine(tt.line)
			tt.assertEvent(t, got)
		})
	}
}

func TestParseMessage(t *testing.T) {
	tests := []testCase{
		{
			name: "message field",
			line: []byte(`{"message":"this is a test message"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.Message != "this is a test message" {
					t.Errorf("expected message 'this is a test message', got %q", e.Message)
				}
			},
		},
		{
			name: "msg field",
			line: []byte(`{"msg":"another test message"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.Message != "another test message" {
					t.Errorf("expected message 'another test message', got %q", e.Message)
				}
			},
		},
		{
			name: "message missing",
			line: []byte(`{"level":"INFO"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.Message != "" {
					t.Errorf("expected empty message, got %q", e.Message)
				}
			},
		},
		{
			name: "message non-string",
			line: []byte(`{"message":12345}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if e.Message != "12345" {
					t.Errorf("expected message '12345' for non-string input, got %q", e.Message)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.ParseLine(tt.line)
			tt.assertEvent(t, got)
		})
	}
}

func TestParseFields(t *testing.T) {
	tests := []testCase{
		{
			name: "additional fields",
			line: []byte(`{"message":"test","user":"alice","id":42}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if len(e.Fields) != 2 {
					t.Errorf("expected 2 additional fields, got %d", len(e.Fields))
				}
				if e.Fields["user"] != "alice" {
					t.Errorf("expected field 'user' to be 'alice', got %v", e.Fields["user"])
				}
				if e.Fields["id"] != float64(42) {
					t.Errorf("expected field 'id' to be 42, got %v", e.Fields["id"])
				}
			},
		},
		{
			name: "no additional fields",
			line: []byte(`{"message":"test event"}`),
			assertEvent: func(t *testing.T, e events.Event) {
				if len(e.Fields) != 0 {
					t.Errorf("expected no additional fields, got %d", len(e.Fields))
				}
			},
		},
		{
			name: "all reserved keys",
			line: []byte(
				`{"timestamp":"2024-01-02T15:04:05Z","level":"INFO","message":"test event"}`,
			),
			assertEvent: func(t *testing.T, e events.Event) {
				if len(e.Fields) != 0 {
					t.Errorf("expected no additional fields, got %d", len(e.Fields))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.ParseLine(tt.line)
			tt.assertEvent(t, got)
		})
	}
}
