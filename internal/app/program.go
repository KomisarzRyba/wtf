package app

import (
	tea "github.com/charmbracelet/bubbletea"
)

type ProgramOptions struct {
	BufferCapacity   int
	MessageFieldName string
}

var defaultOptions = ProgramOptions{
	BufferCapacity:   1024,
	MessageFieldName: "message",
}

func Run() (tea.Model, error) {
	return RunWithOptions(defaultOptions)
}

func RunWithOptions(opts ProgramOptions) (tea.Model, error) {
	cfg := modelConfig{
		bufferCapacity:   opts.BufferCapacity,
		messageFieldName: opts.MessageFieldName,
	}
	model := NewModel(cfg)
	p := tea.NewProgram(model)
	return p.Run()
}
