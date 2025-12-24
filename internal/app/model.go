package app

import (
	"os"

	"github.com/KomisarzRyba/wtf/internal/app/list"
	"github.com/KomisarzRyba/wtf/internal/events"
	"github.com/KomisarzRyba/wtf/internal/parsing"
	tea "github.com/charmbracelet/bubbletea"
)

// Model represents the application state.
type Model struct {
	eventBuffer *events.EventBuffer
	eventParser parsing.Parser
	eventChan   chan events.Event
	list        list.Model
}

type modelConfig struct {
	bufferCapacity   int
	messageFieldName string
}

// NewModel creates a new Model with the given configuration.
func NewModel(cfg modelConfig) Model {
	eventBuffer := events.NewEventBuffer(cfg.bufferCapacity)
	list := list.NewModel(eventBuffer)

	return Model{
		eventBuffer: eventBuffer,
		// TODO: make parser type configurable
		eventParser: parsing.NewJSONParser(parsing.WithMessageKey(cfg.messageFieldName)),
		eventChan:   make(chan events.Event),
		list:        list,
	}
}

// Init initializes the model and starts reading events from stdin.
func (m Model) Init() tea.Cmd {
	go readEvents(os.Stdin, m.eventParser, m.eventChan)
	return readEventCmd(m.eventChan)
}
