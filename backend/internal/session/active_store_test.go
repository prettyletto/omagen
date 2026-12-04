package session

import (
	"errors"
	"os"
	"testing"
)

func TestLoadActiveDistinguishesMissingFromCorruptMarker(t *testing.T) {
	// Cleanup preservation and orphan recovery are implemented and tested by
	// linked issue #59; this test covers only the marker-load distinction.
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
