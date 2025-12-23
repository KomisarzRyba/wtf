package parsing

import (
	"github.com/KomisarzRyba/wtf/internal/events"
)

type Parser interface {
	ParseLine(line []byte) events.Event
	SetMessageKey(key string)
}

type ParserOption func(Parser)

func WithMessageKey(key string) ParserOption {
	return func(p Parser) {
		p.SetMessageKey(key)
	}
}
