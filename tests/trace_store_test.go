package tests

import (
	"testing"

	"github.com/lazymarcus005/marcus-code/internal/trace"
)

func TestTraceStoreRoundTrip(t *testing.T) {
	store, err := trace.NewStore(t.TempDir() + "/marcus.db")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	sessionID, err := store.CreateSession("mock", "say ok")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AppendEvent(sessionID, trace.Event{Type: "final", ResultSummary: "ok"}); err != nil {
		t.Fatal(err)
	}

	session, events, err := store.LoadSession(sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if session.Provider != "mock" {
		t.Fatalf("expected mock provider, got %s", session.Provider)
	}
	if len(events) != 1 || events[0].ResultSummary != "ok" {
		t.Fatalf("unexpected events: %#v", events)
	}
}
