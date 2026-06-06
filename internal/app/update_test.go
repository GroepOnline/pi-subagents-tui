package app

import (
	"encoding/json"
	"io"
	"os"
	"testing"
	"time"

	"github.com/OnlineChef/pi-subagents-tui/internal/payload"
)

// waitForClosed polls a StdinReader's Closed() with a timeout.
func waitForClosed(t *testing.T, sr *StdinReader) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		if sr.Closed() {
			return
		}
		select {
		case <-deadline:
			t.Fatal("stdin goroutine did not exit within timeout")
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
}

// ---------------------------------------------------------------------------
// Stop safety
// ---------------------------------------------------------------------------

func TestStdinReader_StopNilSafe(t *testing.T) {
	sr := NewStdinReader(os.Stdin)
	// cancel is nil before start — must not panic.
	sr.Stop()
}

func TestStdinReader_StopCancelsContext(t *testing.T) {
	sr := NewStdinReader(os.Stdin)
	sr.start()

	// Verify context is not yet done (the goroutine owns the context).
	// We can't access the private context, but we can verify Stop() works.
	sr.Stop()

	// After Stop + pipe close, the goroutine should exit.
	waitForClosed(t, sr)
}

// ---------------------------------------------------------------------------
// Context cancellation stops the goroutine
// ---------------------------------------------------------------------------

func TestStdinReader_ContextCancellation(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()

	sr := NewStdinReader(pr)
	sr.start()

	// Give the goroutine time to start and block on Decode.
	time.Sleep(50 * time.Millisecond)

	// Cancel the context — goroutine should exit.
	sr.Stop()

	// Close the pipe writer so Decode unblocks if it hasn't already.
	pw.Close()

	waitForClosed(t, sr)
}

// ---------------------------------------------------------------------------
// EOF handling
// ---------------------------------------------------------------------------

func TestStdinReader_EOF(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()

	p := payload.CinematicPayload{
		Agents: []payload.AgentInfo{
			{ID: "test-1", Name: "Test", Status: "running"},
		},
	}
	data, _ := json.Marshal(p)
	pw.Write(data)
	pw.Write([]byte("\n"))
	pw.Close()

	sr := NewStdinReader(pr)
	sr.start()

	// Wait for goroutine to exit on EOF.
	waitForClosed(t, sr)

	// Verify the payload was sent to the channel.
	select {
	case got := <-sr.ch:
		if len(got.Agents) != 1 || got.Agents[0].ID != "test-1" {
			t.Errorf("unexpected payload: %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("expected payload on channel")
	}
}

// ---------------------------------------------------------------------------
// Bounded non-blocking send (drains oldest when full)
// ---------------------------------------------------------------------------

func TestStdinReader_BoundedSendDrainsOldest(t *testing.T) {
	sr := NewStdinReader(os.Stdin)

	// Fill the channel to capacity.
	cap := cap(sr.ch)
	for i := 0; i < cap; i++ {
		sr.EnqueueForTest(payload.CinematicPayload{
			Agents: []payload.AgentInfo{{ID: string(rune('A' + i))}},
		})
	}

	// Use the helper to enqueue one more — should drain oldest.
	newPayload := payload.CinematicPayload{
		Agents: []payload.AgentInfo{{ID: "new"}},
	}
	sr.EnqueueForTest(newPayload)

	// Channel should still have cap items.
	if len(sr.ch) != cap {
		t.Errorf("channel length = %d, want %d", len(sr.ch), cap)
	}

	// Drain all — last should be "new".
	items := sr.DrainChForTest()
	if len(items) != cap {
		t.Fatalf("drained %d items, want %d", len(items), cap)
	}
	last := items[len(items)-1]
	if len(last.Agents) == 0 || last.Agents[0].ID != "new" {
		t.Errorf("last payload ID = %q, want %q", last.Agents[0].ID, "new")
	}
}

func TestStdinReader_BoundedSendDirectlyWhenSpace(t *testing.T) {
	sr := NewStdinReader(os.Stdin)

	newPayload := payload.CinematicPayload{
		Agents: []payload.AgentInfo{{ID: "direct"}},
	}
	sr.EnqueueForTest(newPayload)

	p := <-sr.ch
	if len(p.Agents) == 0 || p.Agents[0].ID != "direct" {
		t.Errorf("payload ID = %q, want %q", p.Agents[0].ID, "direct")
	}
}

// ---------------------------------------------------------------------------
// Error channel receives errors
// ---------------------------------------------------------------------------

func TestStdinReader_ErrChReceivesErrors(t *testing.T) {
	sr := NewStdinReader(os.Stdin)

	testErr := io.ErrUnexpectedEOF
	sr.EnqueueErrForTest(testErr)

	select {
	case err := <-sr.errCh:
		if err != testErr {
			t.Errorf("error = %v, want %v", err, testErr)
		}
	case <-time.After(time.Second):
		t.Fatal("expected error on errCh")
	}
}

func TestStdinReader_ErrChNonBlockingWhenFull(t *testing.T) {
	sr := NewStdinReader(os.Stdin)

	sr.EnqueueErrForTest(io.ErrUnexpectedEOF)
	sr.EnqueueErrForTest(io.ErrShortBuffer)

	select {
	case sr.errCh <- io.ErrClosedPipe:
		t.Fatal("should not have sent — channel is full")
	default:
		// expected
	}
}

// ---------------------------------------------------------------------------
// Read()
// ---------------------------------------------------------------------------

func TestStdinReader_ReadReturnsNilWhenClosed(t *testing.T) {
	sr := NewStdinReader(os.Stdin)
	sr.closed.Store(true)

	cmd := sr.Read()
	if cmd != nil {
		t.Fatal("Read should return nil when closed")
	}
}

func TestStdinReader_ReadReturnsCmdWhenOpen(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()
	defer pw.Close()

	sr := NewStdinReader(pr)
	sr.start()

	cmd := sr.Read()
	if cmd == nil {
		t.Fatal("Read should return a non-nil Cmd when open")
	}

	// No data available — should return nil.
	msg := cmd()
	if msg != nil {
		t.Errorf("expected nil message when no data, got %T", msg)
	}

	sr.Stop()
	pw.Close()
	waitForClosed(t, sr)
}

func TestStdinReader_ReadDeliversPayload(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()
	defer pw.Close()

	sr := NewStdinReader(pr)

	// Pre-populate the channel via helper.
	sr.EnqueueForTest(payload.CinematicPayload{
		Agents: []payload.AgentInfo{{ID: "test-deliver", Status: "completed"}},
	})

	cmd := sr.Read()
	if cmd == nil {
		t.Fatal("expected non-nil cmd")
	}

	msg := cmd()
	if msg == nil {
		t.Fatal("expected non-nil message")
	}

	sum, ok := msg.(stateUpdateMsg)
	if !ok {
		t.Fatalf("expected stateUpdateMsg, got %T", msg)
	}
	if len(sum.Agents) != 1 || sum.Agents[0].ID != "test-deliver" {
		t.Errorf("unexpected payload: %+v", sum)
	}

	sr.Stop()
	pw.Close()
	waitForClosed(t, sr)
}

func TestStdinReader_ReadDeliversError(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()
	defer pw.Close()

	sr := NewStdinReader(pr)

	testErr := io.ErrUnexpectedEOF
	sr.EnqueueErrForTest(testErr)

	cmd := sr.Read()
	if cmd == nil {
		t.Fatal("expected non-nil cmd")
	}

	msg := cmd()
	if msg == nil {
		t.Fatal("expected non-nil message")
	}

	errMsg, ok := msg.(stdinErrorMsg)
	if !ok {
		t.Fatalf("expected stdinErrorMsg, got %T", msg)
	}
	if errMsg.err != testErr {
		t.Errorf("error = %v, want %v", errMsg.err, testErr)
	}

	sr.Stop()
	pw.Close()
	waitForClosed(t, sr)
}

// ---------------------------------------------------------------------------
// Integration: full lifecycle with os.Pipe
// ---------------------------------------------------------------------------

func TestStdinReader_FullLifecycle(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()

	sr := NewStdinReader(pr)
	sr.start()

	p := payload.CinematicPayload{
		Agents: []payload.AgentInfo{
			{ID: "lifecycle-1", Name: "Agent 1", Status: "running"},
			{ID: "lifecycle-2", Name: "Agent 2", Status: "completed"},
		},
	}
	data, _ := json.Marshal(p)
	pw.Write(data)
	pw.Write([]byte("\n"))

	select {
	case got := <-sr.ch:
		if len(got.Agents) != 2 {
			t.Errorf("expected 2 agents, got %d", len(got.Agents))
		}
		if got.Agents[0].ID != "lifecycle-1" {
			t.Errorf("agent[0].ID = %q, want %q", got.Agents[0].ID, "lifecycle-1")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for payload")
	}

	pw.Close()
	waitForClosed(t, sr)
}

func TestStdinReader_MultiplePayloads(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()

	sr := NewStdinReader(pr)
	sr.start()

	for i := 0; i < 2; i++ {
		p := payload.CinematicPayload{
			Agents: []payload.AgentInfo{{ID: "multi"}},
		}
		data, _ := json.Marshal(p)
		pw.Write(data)
		pw.Write([]byte("\n"))
	}

	for i := 0; i < 2; i++ {
		select {
		case <-sr.ch:
			// ok
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for payload %d", i)
		}
	}

	pw.Close()
	waitForClosed(t, sr)
}

// ---------------------------------------------------------------------------
// Error path: invalid JSON
// ---------------------------------------------------------------------------

func TestStdinReader_InvalidJSON(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()

	sr := NewStdinReader(pr)
	sr.start()

	pw.Write([]byte("not valid json\n"))

	select {
	case err := <-sr.errCh:
		if err == nil {
			t.Fatal("expected non-nil error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for error")
	}

	sr.Stop()
	pw.Close()
	waitForClosed(t, sr)
}

// ---------------------------------------------------------------------------
// Closed()
// ---------------------------------------------------------------------------

func TestStdinReader_ClosedInitiallyFalse(t *testing.T) {
	sr := NewStdinReader(os.Stdin)
	if sr.Closed() {
		t.Error("Closed() should be false before start")
	}
}

// ---------------------------------------------------------------------------
// EnqueueForTest bounded send via context cancellation
// ---------------------------------------------------------------------------

func TestEnqueueForTest_BoundedSend(t *testing.T) {
	sr := NewStdinReader(os.Stdin)

	// Fill the channel.
	for i := 0; i < cap(sr.ch); i++ {
		sr.EnqueueForTest(payload.CinematicPayload{
			Agents: []payload.AgentInfo{{ID: string(rune('A' + i))}},
		})
	}

	// Verify the bounded send logic handles a full channel.
	newPayload := payload.CinematicPayload{
		Agents: []payload.AgentInfo{{ID: "overflow"}},
	}
	sr.EnqueueForTest(newPayload)

	items := sr.DrainChForTest()
	if len(items) != cap(sr.ch) {
		t.Fatalf("expected %d items, got %d", cap(sr.ch), len(items))
	}
	last := items[len(items)-1]
	if len(last.Agents) == 0 || last.Agents[0].ID != "overflow" {
		t.Errorf("last payload ID = %q, want %q", last.Agents[0].ID, "overflow")
	}
}

// ---------------------------------------------------------------------------
// Integration: New() with custom io.Reader
// ---------------------------------------------------------------------------

func TestNew_WithCustomReader(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()

	// Create Model with injected reader.
	m := New(nil, pr)

	// Verify the Reader is wired to the pipe, not os.Stdin.
	if m.Reader == nil {
		t.Fatal("expected non-nil Reader")
	}

	// Write a payload to the pipe before starting.
	p := payload.CinematicPayload{
		Agents: []payload.AgentInfo{
			{ID: "injected-1", Name: "Injected Agent", Status: "running"},
		},
		ShowActivityStream: true,
		ShowTokenUsage:     true,
	}
	data, _ := json.Marshal(p)
	pw.Write(data)
	pw.Write([]byte("\n"))

	// Init starts the reader goroutine — it should pick up the payload.
	_ = m.Init()

	// Poll for the state update via Reader.Read().
	cmd := m.Reader.Read()
	if cmd == nil {
		t.Fatal("expected non-nil cmd from Read()")
	}

	var msg interface{}
	deadline := time.After(2 * time.Second)
	for msg == nil {
		select {
		case <-deadline:
			t.Fatal("timed out waiting for payload via injected reader")
		default:
			time.Sleep(10 * time.Millisecond)
			cmd = m.Reader.Read()
			if cmd != nil {
				msg = cmd()
			}
		}
	}

	sum, ok := msg.(stateUpdateMsg)
	if !ok {
		t.Fatalf("expected stateUpdateMsg, got %T", msg)
	}
	if len(sum.Agents) != 1 || sum.Agents[0].ID != "injected-1" {
		t.Errorf("unexpected payload: %+v", sum)
	}

	// Verify the Update path also works with the injected reader.
	updated, _ := m.Update(sum)
	um := updated.(Model)
	if len(um.State.Agents) != 1 || um.State.Agents[0].ID != "injected-1" {
		t.Errorf("Model.State not updated: %+v", um.State)
	}

	// Clean shutdown.
	m.Reader.Stop()
	pw.Close()
	waitForClosed(t, m.Reader)
}

func TestNew_DefaultReaderIsOsStdin(t *testing.T) {
	// When no reader is provided, New() should default to os.Stdin.
	// We verify the fallback by passing nil and checking the reader is usable.
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()

	// Pass no reader — New() defaults to os.Stdin. Then replace the
	// internal reader with our pipe so we can control the lifecycle.
	m := New(nil)
	if m.Reader == nil {
		t.Fatal("expected non-nil Reader")
	}
	// Replace the internal decoder to point at our pipe.
	m.Reader.dec = json.NewDecoder(pr)

	cmd := m.Reader.Read()
	if cmd == nil {
		t.Fatal("Read() should return a non-nil cmd for default reader")
	}

	// Verify no data available yet.
	msg := cmd()
	if msg != nil {
		t.Errorf("expected nil message when no data, got %T", msg)
	}

	m.Reader.Stop()
	pw.Close()
	waitForClosed(t, m.Reader)
}

func TestNew_WithNilReaderDefaultsToOsStdin(t *testing.T) {
	// When nil is explicitly passed, it should default to os.Stdin.
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pr.Close()

	m := New(nil, nil)
	if m.Reader == nil {
		t.Fatal("expected non-nil Reader")
	}
	// Replace the internal decoder to point at our pipe.
	m.Reader.dec = json.NewDecoder(pr)

	cmd := m.Reader.Read()
	if cmd == nil {
		t.Fatal("Read() should return a non-nil cmd when nil reader passed")
	}

	// Verify no data available yet.
	msg := cmd()
	if msg != nil {
		t.Errorf("expected nil message when no data, got %T", msg)
	}

	m.Reader.Stop()
	pw.Close()
	waitForClosed(t, m.Reader)
}
