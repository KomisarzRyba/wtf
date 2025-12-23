package app

import (
	"github.com/KomisarzRyba/wtf/internal/events"
	tea "github.com/charmbracelet/bubbletea"
)

// Update handles messages and updates the model accordingly.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
	case events.Event:
		m.eventBuffer.Push(msg)
		items := append(m.list.Items(), &EventItem{event: msg})
		return m, tea.Batch(
			m.list.SetItems(items),
			readEventCmd(m.eventChan),
		)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}
