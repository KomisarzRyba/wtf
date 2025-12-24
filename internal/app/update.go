package app

import (
	"github.com/KomisarzRyba/wtf/internal/events"
	tea "github.com/charmbracelet/bubbletea"
)

// Update handles messages and updates the model accordingly.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "up", "k":
			m.list.CursorUp()
			return m, nil

		case "down", "j":
			m.list.CursorDown()
			return m, nil
		}
	case events.Event:
		m.eventBuffer.Push(msg)
		return m, readEventCmd(m.eventChan)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}
