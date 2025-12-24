package list

import (
	"fmt"

	"github.com/KomisarzRyba/wtf/internal/app/list/item"
	"github.com/KomisarzRyba/wtf/internal/events"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var listBaseStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	Padding(1, 2)

type Model struct {
	buffer *events.EventBuffer
	cursor int
}

func NewModel(buffer *events.EventBuffer) Model {
	return Model{
		buffer: buffer,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	return m, nil
}

func (m Model) View() string {
	itemsView := ""
	items := m.items()
	for _, it := range items {
		itemsView += it.View() + "\n"
	}
	countView := fmt.Sprintf("\nTotal events: %d", len(items))
	return listBaseStyle.Render(itemsView + countView)
}

func (m *Model) CursorUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}

func (m *Model) CursorDown() {
	if m.cursor < m.buffer.Size()-1 {
		m.cursor++
	}
}

func (m Model) items() []item.Model {
	// TODO: filtering
	events := m.buffer.Events()
	items := make([]item.Model, len(events))
	for i, ev := range events {
		item := item.NewModelFromEvent(ev)
		item.SetHovered(i == m.cursor)
		items[i] = item
	}
	return items
}
