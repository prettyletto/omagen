package session

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/prettyletto/omagen/backend/internal/barprofile"
	"github.com/prettyletto/omagen/backend/internal/fsutil"
)

func TestActiveSessionLifecycleAndRecovery(t *testing.T) {
	store := testStore(t)
	fake := &fakeOmarchy{theme: "source", background: BackgroundRef{Kind: "external", Path: "/tmp/bg"}}
	service := NewService(store, fake)

	begin, err := service.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Begin(); !errors.Is(err, ErrActiveSession) {
		t.Fatalf("second begin error = %v", err)
	}
	status, err := service.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !status.Active || !status.Recoverable || status.SessionID != begin.SessionID {
		t.Fatalf("status = %#v", status)
	}

	fake.theme = "changed"
	fake.background = BackgroundRef{Kind: "external", Path: "/tmp/other"}
	recovered, err := service.RecoverActive()
	if err != nil {
		t.Fatal(err)
	}
	if !recovered.Recovered || recovered.SessionID != begin.SessionID {
		t.Fatalf("recover = %#v", recovered)
	}
	status, err = service.Status()
	if err != nil {
		t.Fatal(err)
	}
	if status.Active {
		t.Fatalf("session remained active: %#v", status)
	}
}

func TestCorruptActiveMarkerIsNeverSilentlyIgnored(t *testing.T) {
	store := testStore(t)
	if err := os.MkdirAll(store.StateRoot(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.ActivePath(), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.LoadActive(); !errors.Is(err, ErrActiveSessionCorrupt) {
		t.Fatalf("error = %v", err)
	}
	if _, err := NewService(store, &fakeOmarchy{}).Status(); !errors.Is(err, ErrActiveSessionCorrupt) {
		t.Fatalf("status error = %v", err)
	}
}

func TestFailedRecoveryPreservesActiveState(t *testing.T) {
	store := testStore(t)
	fake := &fakeOmarchy{theme: "source", background: BackgroundRef{Kind: "external", Path: "/tmp/bg"}, restoreBackgroundErr: errors.New("background unavailable")}
	service := NewService(store, fake)
	begin, err := service.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.RecoverActive(); err == nil {
		t.Fatal("expected recovery failure")
	}
	if _, _, err := store.LoadActive(); err != nil {
		t.Fatalf("active marker was removed: %v", err)
	}
	if _, err := store.Load(begin.SessionID); err != nil {
		t.Fatalf("rollback record was removed: %v", err)
	}
}

func TestConcurrentBeginCreatesOneActiveSession(t *testing.T) {
	store := testStore(t)
	fake := &fakeOmarchy{theme: "source", background: BackgroundRef{Kind: "external", Path: "/tmp/bg"}}
	service := NewService(store, fake)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := service.Begin(); results <- err }()
	}
	wg.Wait()
	close(results)
	var successes, activeErrors int
	for err := range results {
		if err == nil {
			successes++
		}
		if errors.Is(err, ErrActiveSession) {
			activeErrors++
		}
	}
	if successes != 1 || activeErrors != 1 {
		t.Fatalf("successes=%d activeErrors=%d", successes, activeErrors)
	}
}

func TestRecoverOrphanRestoresBaselineThenCleansAndDeletesOnlySelectedCandidate(t *testing.T) {
	store := testStore(t)
	selected := testRecord("orphan-selected")
	unselected := testRecord("orphan-unselected")
	for _, record := range []Record{selected, unselected} {
		if err := store.Save(record); err != nil {
			t.Fatal(err)
		}
	}
	fake := &fakeOmarchy{
		theme:      "changed-theme",
		background: BackgroundRef{Kind: "external", Path: "/tmp/changed.png"},
	}
	service := NewService(store, fake)
	previewCalled := false
	result, err := service.RecoverOrphan(selected.SessionID, func(sessionID string) error {
		previewCalled = true
		if sessionID != selected.SessionID {
			t.Fatalf("preview cleanup session = %q, want %q", sessionID, selected.SessionID)
		}
		if fake.theme != selected.OriginalTheme || fake.background != selected.OriginalBackground {
			t.Fatalf("preview cleanup ran before baseline verification: theme=%q background=%#v", fake.theme, fake.background)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Recovered || result.SessionID != selected.SessionID || !previewCalled {
		t.Fatalf("recovery=%#v previewCalled=%t", result, previewCalled)
	}
	if _, err := store.Load(selected.SessionID); err == nil {
		t.Fatal("selected session record was not cleared after successful recovery")
	}
	if _, err := store.Load(unselected.SessionID); err != nil {
		t.Fatalf("unselected candidate was removed: %v", err)
	}
	if _, exists, err := store.LoadActive(); err != nil || exists {
		t.Fatalf("orphan recovery created an active marker: exists=%t err=%v", exists, err)
	}
}

func TestRecoverOrphanStoreDeleteFailureRetainsBarSnapshotForRetry(t *testing.T) {
	store := testStore(t)
	record := testRecord("orphan-bar-delete-retry")
	persistedSnapshot := barprofile.Snapshot{
		SchemaVersion: barprofile.SchemaVersion,
		ConfigPath:    "/home/user/.config/omarchy/shell.json",
		ConfigExists:  true,
		ConfigMode:    0o600,
		Config:        []byte("original shell config"),
	}
	recordSnapshot := persistedSnapshot
	recordSnapshot.Config = nil
	record.BarSnapshot = &recordSnapshot
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	barStore := &retryableBarSnapshotStore{snapshot: persistedSnapshot, exists: true}
	fake := &fakeOmarchy{theme: "changed", background: BackgroundRef{Kind: "external", Path: "/tmp/changed.png"}}
	service := NewService(store, fake, barStore)

	// Store.Delete removes the session directory before trying to remove its
	// legacy protocol journal. A file at the protocol parent makes that final
	// step fail, so the service must retain both retry inputs.
	protocolRoot := filepath.Join(store.StateRoot(), "protocol")
	if err := os.WriteFile(protocolRoot, []byte("block protocol cleanup"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := service.RecoverOrphan(record.SessionID, nil); err == nil {
		t.Fatal("expected session deletion failure")
	}
	if _, err := store.Load(record.SessionID); err != nil {
		t.Fatalf("session record was not restored after delete failure: %v", err)
	}
	if !barStore.exists {
		t.Fatal("bar snapshot was deleted before session-record deletion succeeded")
	}
	if len(barStore.restoredConfigs) != 1 || barStore.restoredConfigs[0] != string(persistedSnapshot.Config) {
		t.Fatalf("first recovery restored configs = %#v", barStore.restoredConfigs)
	}

	if err := os.Remove(protocolRoot); err != nil {
		t.Fatal(err)
	}
	result, err := service.RecoverOrphan(record.SessionID, nil)
	if err != nil || !result.Recovered {
		t.Fatalf("retry recovery=%#v err=%v", result, err)
	}
	if _, err := store.Load(record.SessionID); err == nil {
		t.Fatal("session record remains after successful retry")
	}
	if barStore.exists {
		t.Fatal("bar snapshot remains after successful retry")
	}
	if len(barStore.restoredConfigs) != 2 || barStore.restoredConfigs[1] != string(persistedSnapshot.Config) {
		t.Fatalf("retry restored configs = %#v", barStore.restoredConfigs)
	}
}

func TestRecoverOrphanLegacyStoreDeleteFailureRetainsSingleCandidateAndBarSnapshotForRetry(t *testing.T) {
	store := testStore(t)
	legacyRoot := filepath.Join(t.TempDir(), "legacy-sessions")
	store.legacyRoot = legacyRoot
	record := testRecord("orphan-legacy-delete-retry")
	persistedSnapshot := barprofile.Snapshot{
		SchemaVersion: barprofile.SchemaVersion,
		ConfigPath:    "/home/user/.config/omarchy/shell.json",
		ConfigExists:  true,
		ConfigMode:    0o600,
		Config:        []byte("original shell config"),
	}
	recordSnapshot := persistedSnapshot
	recordSnapshot.Config = nil
	record.BarSnapshot = &recordSnapshot
	if err := (&Store{root: legacyRoot}).Save(record); err != nil {
		t.Fatal(err)
	}
	barStore := &retryableBarSnapshotStore{snapshot: persistedSnapshot, exists: true}
	fake := &fakeOmarchy{theme: "changed", background: BackgroundRef{Kind: "external", Path: "/tmp/changed.png"}}
	service := NewService(store, fake, barStore)

	legacyDir := filepath.Join(legacyRoot, record.SessionID)
	failRemoval := true
	store.removeAll = func(path string) error {
		if filepath.Clean(path) == filepath.Clean(legacyDir) && failRemoval {
			failRemoval = false
			return errors.New("injected legacy session directory removal failure")
		}
		return fsutil.RemoveAllAndSync(path)
	}
	if _, err := service.RecoverOrphan(record.SessionID, nil); err == nil {
		t.Fatal("expected legacy session directory deletion failure")
	}
	if _, err := store.Load(record.SessionID); err != nil {
		t.Fatalf("legacy session record was not available after delete failure: %v", err)
	}
	candidates, err := store.ListOrphanCandidates()
	if err != nil {
		t.Fatalf("list candidates after legacy deletion failure: %v", err)
	}
	if len(candidates) != 1 || candidates[0].SessionID != record.SessionID {
		t.Fatalf("candidates after legacy deletion failure = %#v", candidates)
	}
	if _, err := os.Stat(store.primarySessionDir(record.SessionID)); !os.IsNotExist(err) {
		t.Fatalf("failed legacy deletion created a primary-root duplicate: %v", err)
	}
	if !barStore.exists {
		t.Fatal("bar snapshot was deleted before session-record deletion succeeded")
	}
	if len(barStore.restoredConfigs) != 1 || barStore.restoredConfigs[0] != string(persistedSnapshot.Config) {
		t.Fatalf("first recovery restored configs = %#v", barStore.restoredConfigs)
	}

	result, err := service.RecoverOrphan(record.SessionID, nil)
	if err != nil || !result.Recovered {
		t.Fatalf("retry recovery=%#v err=%v", result, err)
	}
	if _, err := store.Load(record.SessionID); err == nil {
		t.Fatal("session record remains after successful retry")
	}
	if barStore.exists {
		t.Fatal("bar snapshot remains after successful retry")
	}
	if len(barStore.restoredConfigs) != 2 || barStore.restoredConfigs[1] != string(persistedSnapshot.Config) {
		t.Fatalf("retry restored configs = %#v", barStore.restoredConfigs)
	}
}

func TestRecoverOrphanFailureBoundariesRetainSessionRecord(t *testing.T) {
	tests := []struct {
		name         string
		prepare      func(*fakeOmarchy)
		previewErr   error
		barDeleteErr error
		wantPreview  bool
	}{
		{name: "theme restore", prepare: func(fake *fakeOmarchy) { fake.restoreThemeErr = errors.New("theme restore failed") }},
		{name: "theme verification", prepare: func(fake *fakeOmarchy) { fake.keepThemeAfterRestore = true }},
		{name: "background restore", prepare: func(fake *fakeOmarchy) { fake.restoreBackgroundErr = errors.New("background restore failed") }},
		{name: "background verification", prepare: func(fake *fakeOmarchy) { fake.keepBackgroundAfterRestore = true }},
		{name: "preview cleanup", previewErr: errors.New("preview cleanup failed"), wantPreview: true},
		{name: "bar snapshot cleanup", barDeleteErr: errors.New("snapshot cleanup failed"), wantPreview: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := testStore(t)
			record := testRecord("orphan-failure")
			if tc.barDeleteErr != nil {
				record.BarSnapshot = &barprofile.Snapshot{}
			}
			if err := store.Save(record); err != nil {
				t.Fatal(err)
			}
			fake := &fakeOmarchy{theme: "changed", background: BackgroundRef{Kind: "external", Path: "/tmp/changed.png"}}
			if tc.prepare != nil {
				tc.prepare(fake)
			}
			barStore := &orphanRecoveryBarStore{deleteErr: tc.barDeleteErr}
			service := NewService(store, fake, barStore)
			previewCalled := false
			if _, err := service.RecoverOrphan(record.SessionID, func(string) error {
				previewCalled = true
				return tc.previewErr
			}); err == nil {
				t.Fatal("expected orphan recovery failure")
			}
			if previewCalled != tc.wantPreview {
				t.Fatalf("previewCalled=%t, want %t", previewCalled, tc.wantPreview)
			}
			if _, err := store.Load(record.SessionID); err != nil {
				t.Fatalf("session record was removed after recovery failure: %v", err)
			}
			if _, exists, err := store.LoadActive(); err != nil || exists {
				t.Fatalf("failed recovery created an active marker: exists=%t err=%v", exists, err)
			}
		})
	}
}

type orphanRecoveryBarStore struct {
	deleteErr error
}

func (s *orphanRecoveryBarStore) Capture(string) (barprofile.Snapshot, error) {
	return barprofile.Snapshot{}, nil
}
func (s *orphanRecoveryBarStore) LoadSnapshot(string) (barprofile.Snapshot, error) {
	return barprofile.Snapshot{}, nil
}
func (s *orphanRecoveryBarStore) Restore(barprofile.Snapshot) error              { return nil }
func (s *orphanRecoveryBarStore) SaveSnapshot(string, barprofile.Snapshot) error { return nil }
func (s *orphanRecoveryBarStore) DeleteSnapshot(string) error                    { return s.deleteErr }

type retryableBarSnapshotStore struct {
	snapshot        barprofile.Snapshot
	exists          bool
	restoredConfigs []string
}

func (s *retryableBarSnapshotStore) Capture(string) (barprofile.Snapshot, error) {
	return s.snapshot, nil
}
func (s *retryableBarSnapshotStore) LoadSnapshot(string) (barprofile.Snapshot, error) {
	if !s.exists {
		return barprofile.Snapshot{}, os.ErrNotExist
	}
	return s.snapshot, nil
}
func (s *retryableBarSnapshotStore) Restore(snapshot barprofile.Snapshot) error {
	s.restoredConfigs = append(s.restoredConfigs, string(snapshot.Config))
	return nil
}
func (s *retryableBarSnapshotStore) SaveSnapshot(_ string, snapshot barprofile.Snapshot) error {
	s.snapshot = snapshot
	s.exists = true
	return nil
}
func (s *retryableBarSnapshotStore) DeleteSnapshot(string) error {
	s.exists = false
	return nil
}
