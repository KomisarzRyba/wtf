package app

import (
	"bufio"
	"fmt"
	"io"
	"time"

	"github.com/KomisarzRyba/wtf/internal/events"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	timestampStyle = lipgloss.NewStyle().Faint(true)
	levelBaseStyle = lipgloss.NewStyle().Bold(true)
	messageStyle   = lipgloss.NewStyle()
	fieldStyles    = struct {
		Key   lipgloss.Style
		Value lipgloss.Style
	}{
		Key:   lipgloss.NewStyle().Bold(true),
		Value: lipgloss.NewStyle().Italic(true),
	}
)

func levelStyleFor(level events.Level) lipgloss.Style {
	switch level {
	case events.LevelDebug:
		return levelBaseStyle.Foreground(lipgloss.Color("240"))
	case events.LevelInfo:
		return levelBaseStyle.Foreground(lipgloss.Color("33"))
	case events.LevelWarn:
		return levelBaseStyle.Foreground(lipgloss.Color("214"))
	case events.LevelError:
		return levelBaseStyle.Foreground(lipgloss.Color("196"))
	case events.LevelFatal:
		return levelBaseStyle.Foreground(lipgloss.Color("199"))
	default:
		return levelBaseStyle
	}
}

// EventItem represents an event in the list.
type EventItem struct {
	event events.Event
}

// FilterValue returns the value used for filtering/searching.
func (e *EventItem) FilterValue() string {
	return string(e.event.Raw)
}

// EventItemDelegate handles rendering and behavior of EventItems in the list.
type EventItemDelegate struct{}

// newEventItemDelegate creates a new EventItemDelegate.
func newEventItemDelegate() *EventItemDelegate {
	return &EventItemDelegate{}
}

// Height returns the height of a list item.
func (d *EventItemDelegate) Height() int {
	return 3
}

// Render renders the list item.
func (d *EventItemDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	eventItem, ok := item.(*EventItem)
	if !ok {
		return
	}
	event := eventItem.event

	buffer := bufio.NewWriter(w)
	_, _ = buffer.WriteString(timestampStyle.Render(event.Timestamp.Format(time.RFC3339)))
	_, _ = buffer.WriteString("\n")
	_, _ = buffer.WriteString(
		levelStyleFor(event.Level).Render(fmt.Sprintf("[%s]", event.Level)),
	)
	if event.Message != "" {
		_, _ = buffer.WriteString(" ")
		_, _ = buffer.WriteString(messageStyle.Render(event.Message))
	}
	_, _ = buffer.WriteString("\n")

	_ = buffer.Flush()
}

// Spacing returns the spacing between list items.
func (d *EventItemDelegate) Spacing() int {
	return 0
}

// Update handles messages for the list item delegate.
func (d *EventItemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}
