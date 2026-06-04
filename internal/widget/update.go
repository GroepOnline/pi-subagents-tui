package widget

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"
)

// stateUpdateMsg is sent when a new payload is received from stdin.
type stateUpdateMsg CinematicPayload

// stdinClosedMsg is sent when stdin reaches EOF.
type stdinClosedMsg struct{}

// stdinErrorMsg is sent when a line cannot be parsed.
type stdinErrorMsg struct {
	err error
}

var (
	stdinCh     = make(chan string, 1)
	stdinOnce   sync.Once
	stdinReader *bufio.Scanner
	stdinClosed atomic.Bool // Track if stdin has been closed
)

func initStdinReader() {
	stdinReader = bufio.NewScanner(os.Stdin)
	go func() {
		for stdinReader.Scan() {
			line := stdinReader.Text()
			stdinCh <- line
		}
		if err := stdinReader.Err(); err != nil {
			// Stdin read error - will be handled by stdinClosed check
		}
		stdinClosed.Store(true)
		close(stdinCh)
	}()
}

// startStdinReader returns a command that reads from the stdin channel.
func startStdinReader() tea.Cmd {
	// If stdin is already closed, don't restart the reader
	if stdinClosed.Load() {
		return nil
	}
	stdinOnce.Do(initStdinReader)
	return func() tea.Msg {
		select {
		case line, ok := <-stdinCh:
			if !ok {
				return stdinClosedMsg{}
			}
			var payload CinematicPayload
			err := json.Unmarshal([]byte(line), &payload)
			if err == nil {
				return stateUpdateMsg(payload)
			}
			return stdinErrorMsg{err: err}
		default:
			// No data available yet, return nil to avoid blocking
			return nil
		}
	}
}