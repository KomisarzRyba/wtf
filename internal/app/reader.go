package app

import (
	"bufio"
	"io"

	"github.com/KomisarzRyba/wtf/internal/events"
	"github.com/KomisarzRyba/wtf/internal/parsing"
	tea "github.com/charmbracelet/bubbletea"
)

// readEvents reads log lines from the given reader, parses them, and sends
// events to the output channel. It closes the channel when done or on error.
func readEvents(r io.Reader, parser parsing.Parser, out chan<- events.Event) {
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Bytes()
		event := parser.ParseLine(line)
		out <- event
	}

	if err := scanner.Err(); err != nil {
		out <- events.Event{
			ParseErr: err,
			Raw:      []byte("scanner error"),
		}
	}

	close(out)
}

// readEventCmd returns a tea.Cmd that reads the next event from the channel.
func readEventCmd(eventChan <-chan events.Event) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-eventChan
		if !ok {
			return nil
		}
		return event
	}
}
