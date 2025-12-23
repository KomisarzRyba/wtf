package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/KomisarzRyba/wtf/internal/app"
)

func main() {
	var (
		bufferCapacity = flag.Int("buffer-capacity", 1024, "Capacity of the event buffer")
		messageField   = flag.String(
			"message-field",
			"message",
			"Name of the field to use as the main message",
		)
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "A TUI log viewer that reads JSON log lines from stdin.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	opts := app.ProgramOptions{
		BufferCapacity:   *bufferCapacity,
		MessageFieldName: *messageField,
	}

	if _, err := app.RunWithOptions(opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
