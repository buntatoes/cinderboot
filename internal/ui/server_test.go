// SPDX-License-Identifier: GPL-3.0-only
package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/buntatoes/cinderboot/internal/flash"
)

func TestBroadcastPreservesTerminalEventWhenBufferFull(t *testing.T) {
	st := &serverState{
		subs: make(map[chan flash.ProgressEvent]struct{}),
	}
	ch := make(chan flash.ProgressEvent, 2)
	st.subs[ch] = struct{}{}

	st.broadcast(flash.ProgressEvent{Phase: "flashing", Percent: 10})
	st.broadcast(flash.ProgressEvent{Phase: "flashing", Percent: 20})
	// Channel is now full; a terminal event must still be delivered.
	st.broadcast(flash.ProgressEvent{Phase: "complete", Percent: 100, Done: true})

	var sawDone bool
	for len(ch) > 0 {
		ev := <-ch
		if ev.Done && ev.Phase == "complete" {
			sawDone = true
		}
	}
	if !sawDone {
		t.Fatalf("expected terminal Done event to be preserved when subscriber buffer was full")
	}
}

func TestHandleQuitCancelsActiveFlash(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	st := &serverState{
		active:      true,
		cancelFlash: cancel,
		subs:        make(map[chan flash.ProgressEvent]struct{}),
		shutdownCh:  make(chan struct{}),
	}

	req := httptest.NewRequest(http.MethodPost, "/api/quit", nil)
	rec := httptest.NewRecorder()
	st.handleQuit(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from handleQuit, got %d", rec.Code)
	}
	if ctx.Err() == nil {
		t.Fatalf("expected handleQuit to cancel active flash context")
	}
}
