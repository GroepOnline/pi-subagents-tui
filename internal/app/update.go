package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/OnlineChef/pi-subagents-tui/internal/payload"
)

// stateUpdateMsg signals a new payload from stdin.
type stateUpdateMsg payload.CinematicPayload

// stdinClosedMsg signals stdin EOF.
type stdinClosedMsg struct{}

// stdinErrorMsg carries a parse error.
type stdinErrorMsg struct{ err error }

// StdinReader reads JSON payloads from an io.Reader in a background goroutine
// and delivers them as Bubble Tea messages. All state is encapsulated in the
// struct, making it safe to create multiple instances (e.g. for testing).
type StdinReader struct {
	dec    *json.Decoder
	once   sync.Once
	ch     chan payload.CinematicPayload
	errCh  chan error
	closed atomic.Bool
	cancel context.CancelFunc
}

// NewStdinReader creates a StdinReader that reads from the given io.Reader.
func NewStdinReader(r io.Reader) *StdinReader {
	return &StdinReader{
		dec:   json.NewDecoder(r),
		ch:    make(chan payload.CinematicPayload, 16),
		errCh: make(chan error, 2),
	}
}

// start launches the background goroutine. It is safe to call multiple times;
// only the first call starts the goroutine (via sync.Once).
func (s *StdinReader) start() {
	s.once.Do(s.run)
}

// Stop cancels the background goroutine for clean shutdown.
func (s *StdinReader) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
}

// Closed reports whether the reader has hit EOF or been stopped.
func (s *StdinReader) Closed() bool {
	return s.closed.Load()
}

// Read returns a Bubble Tea command that polls for the next message.
// Returns nil (no-op) when the reader is closed or no data is available.
func (s *StdinReader) Read() tea.Cmd {
	if s.closed.Load() {
		return nil
	}
	s.start()
	return func() tea.Msg {
		select {
		case p, ok := <-s.ch:
			if !ok {
				return stdinClosedMsg{}
			}
			return stateUpdateMsg(p)
		case err := <-s.errCh:
			return stdinErrorMsg{err: err}
		default:
			return nil
		}
	}
}

// EnqueueForTest sends a payload to the channel using the bounded non-blocking
// send logic. Used in tests to exercise the same code path as the goroutine.
func (s *StdinReader) EnqueueForTest(p payload.CinematicPayload) {
	select {
	case s.ch <- p:
	default:
		select {
		case <-s.ch:
		default:
		}
		select {
		case s.ch <- p:
		default:
		}
	}
}

// EnqueueErrForTest sends an error to the error channel (non-blocking).
func (s *StdinReader) EnqueueErrForTest(err error) {
	select {
	case s.errCh <- err:
	default:
	}
}

// DrainChForTest returns all buffered payloads from the channel.
func (s *StdinReader) DrainChForTest() []payload.CinematicPayload {
	var items []payload.CinematicPayload
	for len(s.ch) > 0 {
		items = append(items, <-s.ch)
	}
	return items
}

func (s *StdinReader) run() {
	var ctx context.Context
	ctx, s.cancel = context.WithCancel(context.Background())
	go func() {
		defer func() { s.closed.Store(true) }()
		for {
			// Check cancellation before blocking on I/O
			select {
			case <-ctx.Done():
				return
			default:
			}

			var p payload.CinematicPayload
			err := s.dec.Decode(&p)
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				// Check cancellation after decode error (may be caused by closed stdin)
				select {
				case <-ctx.Done():
					return
				default:
				}
				// Non-blocking send so the goroutine never blocks on error reporting
				select {
				case s.errCh <- err:
				default:
				}
				continue
			}

			// Bounded non-blocking send, prefer fresh data
			select {
			case <-ctx.Done():
				return
			case s.ch <- p:
			default:
				// Drain oldest, then try non-blocking send
				select {
				case <-s.ch:
				default:
				}
				select {
				case <-ctx.Done():
					return
				case s.ch <- p:
				default:
				}
			}
		}
	}()
}
