package main

import (
	"context"
	"time"
)

// The HID reader never waits on a browser. Each tab has its own event cursor.
// Keep only control indices in memory, never the contents of assigned actions.
type inputHistory struct {
	recent  [128]int
	changed chan struct{}
}

// Caller holds the model's mutex. Sequence numbers start at 1.
func (h *inputHistory) record(seq, control int) {
	h.recent[(seq-1)%len(h.recent)] = control
	if h.changed != nil {
		close(h.changed)
		h.changed = nil
	}
}

func (h *inputHistory) since(after, latest int) []int {
	if after < 0 || after >= latest {
		return nil
	}
	after = max(after, latest-len(h.recent))
	batch := make([]int, latest-after)
	for i := range batch {
		batch[i] = h.recent[(after+i)%len(h.recent)]
	}
	return batch
}

// While idle keep the same status update cadence for USB/setting changes.
// A physical input wakes all current listeners immediately.
func (a *app) waitInput(ctx context.Context, after int) {
	a.mu.Lock()
	if a.status.Event != after {
		a.mu.Unlock()
		return
	}
	if a.inputs.changed == nil {
		a.inputs.changed = make(chan struct{})
	}
	ch := a.inputs.changed
	a.mu.Unlock()
	select {
	case <-ch:
	case <-ctx.Done():
	case <-time.After(400 * time.Millisecond):
	}
}
