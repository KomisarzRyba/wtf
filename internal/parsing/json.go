package parsing

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/KomisarzRyba/wtf/internal/events"
)

const DefaultMessageKey = "message"

type JSONParser struct {
	messageKey string
}

func (p *JSONParser) SetMessageKey(key string) {
	p.messageKey = key
}

func NewJSONParser(opts ...ParserOption) *JSONParser {
	p := &JSONParser{
		messageKey: DefaultMessageKey,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// ParseLine parses a single log line in JSON format into an events.Event.
func (p *JSONParser) ParseLine(line []byte) events.Event {
	var obj map[string]any

	if err := json.Unmarshal(line, &obj); err != nil {
		return events.Event{
			Raw:      line,
			ParseErr: err,
		}
	}

	var event events.Event
	event.Raw = line

	parsedKeys := make(map[string]struct{})
	markParsed := func(key string) {
		parsedKeys[key] = struct{}{}
	}

	// timestamp defaults to zero value
	if ts, ok := parseTimestamp(obj, markParsed); ok {
		event.Timestamp = ts
	}

	// level defaults to Info
	event.Level = parseLevel(obj, markParsed)

	// message defaults to empty string
	event.Message = parseMessage(obj, p.messageKey, markParsed)

	// copy remaining fields
	event.Fields = make(map[string]any)
	for k, v := range obj {
		// skip already parsed keys
		if _, parsed := parsedKeys[k]; parsed {
			continue
		}
		event.Fields[k] = v
	}

	return event
}

var timestampKeys = []string{
	"timestamp",
	"time",
	"ts",
	"date",
	"datetime",
}

const commonLogTimeFormat = "02/Jan/2006:15:04:05 -0700"

var timeFormats = []string{
	time.RFC3339,
	time.UnixDate,
	commonLogTimeFormat,
}

func parseTimestamp(obj map[string]any, markParsed func(key string)) (time.Time, bool) {
	for _, key := range timestampKeys {
		val, ok := obj[key]
		if !ok {
			continue
		}

		switch v := val.(type) {
		case string:
			for _, format := range timeFormats {
				t, err := time.Parse(format, v)
				if err != nil {
					continue
				}
				markParsed(key)
				return t, true
			}
		default:
			continue
		}
	}

	return time.Time{}, false
}

var levelKeys = []string{
	"level",
	"lvl",
	"severity",
}

func parseLevel(obj map[string]any, markParsed func(key string)) events.Level {
	for _, key := range levelKeys {
		val, ok := obj[key]
		if !ok {
			continue
		}
		lvlStr, ok := val.(string)
		if !ok {
			continue
		}
		lvlStr = strings.ToUpper(lvlStr)
		lvl, valid := events.ParseLevel(lvlStr)
		if valid {
			markParsed(key)
			return lvl
		}
	}
	return events.LevelInfo
}

var fallbackMessageKeys = []string{
	"message",
	"msg",
	"body",
	"event",
}

func parseMessage(obj map[string]any, messageKey string, markParsed func(key string)) string {
	// try custom message key first
	if val, ok := obj[messageKey]; ok {
		msgStr := fmt.Sprintf("%v", val)
		markParsed(messageKey)
		return msgStr
	}

	// try fallback keys
	for _, key := range fallbackMessageKeys {
		val, ok := obj[key]
		if !ok {
			continue
		}
		msgStr := fmt.Sprintf("%v", val)
		markParsed(key)
		return msgStr
	}
	return ""
}
