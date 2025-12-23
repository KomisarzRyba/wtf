package app

// View renders the current state of the model.
func (m Model) View() string {
	return m.list.View()
}
