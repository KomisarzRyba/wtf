package item

import (
	"github.com/KomisarzRyba/wtf/internal/events"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	itemBaseStyle  = lipgloss.NewStyle()
	timestampStyle = lipgloss.NewStyle().Faint(true)
	messageStyle   = lipgloss.NewStyle()
)

func levelColor(level events.Level) lipgloss.Color {
	switch level {
	case events.LevelDebug:
		return lipgloss.Color("32") // green
	case events.LevelInfo:
		return lipgloss.Color("34") // blue
	case events.LevelWarn:
		return lipgloss.Color("33") // yellow
	case events.LevelError, events.LevelFatal:
		return lipgloss.Color("31") // red
	default:
		return lipgloss.Color("37") // white
	}
}

func levelStyle(level events.Level) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(levelColor(level)).Bold(true)
}

type Model struct {
	event   events.Event
	hovered bool
}

func NewModel() Model {
	return Model{}
}

func NewModelFromEvent(event events.Event) Model {
	return Model{
		event: event,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	return m, nil
}

func (m Model) View() string {
	timestamp := timestampStyle.Render(m.event.Timestamp.Format("2006-01-02 15:04:05"))
	level := levelStyle(m.event.Level).Render(m.event.Level.String())
	message := messageStyle.Render(m.event.Message)

	style := itemBaseStyle
	if m.hovered {
		style = style.Transform(func(s string) string {
			return lipgloss.JoinHorizontal(lipgloss.Center, "▶ ", s)
		})
	}

	return style.
		Render(
			lipgloss.JoinVertical(
				lipgloss.Left,
				timestamp,
				lipgloss.JoinHorizontal(lipgloss.Top, level, " ", message),
			),
		)
}

func (m *Model) SetHovered(hovered bool) {
	m.hovered = hovered
}
