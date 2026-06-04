package widget

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"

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
)

func initStdinReader() {
	stdinReader = bufio.NewScanner(os.Stdin)
	go func() {
		for stdinReader.Scan() {
			line := stdinReader.Text()
			stdinCh <- line
		}
		if err := stdinReader.Err(); err != nil {
			// We can't send tea.Msg from here, so we'll handle errors in the cmd
			// For now, just stop reading
		}
		close(stdinCh)
	}()
}

// startStdinReader returns a command that reads from the stdin channel.
func startStdinReader() tea.Cmd {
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
