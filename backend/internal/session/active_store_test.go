package session

import (
	"errors"
	"os"
	"testing"
)

func TestLoadActiveDistinguishesMissingFromCorruptMarker(t *testing.T) {
	// Orphan recovery behavior tracked by issue #59 is still pending; this test
	// covers only the distinction between a missing and corrupt marker.
	store := testStore(t)

	if _, exists, err := store.LoadActive(); err != nil || exists {
		t.Fatalf("missing marker: exists=%v err=%v, want no active session without error", exists, err)
	}

	if err := os.MkdirAll(store.StateRoot(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.ActivePath(), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, exists, err := store.LoadActive(); !exists || !errors.Is(err, ErrActiveSessionCorrupt) {
		t.Fatalf("corrupt marker: exists=%v err=%v, want marker present with ErrActiveSessionCorrupt", exists, err)
	}
}
