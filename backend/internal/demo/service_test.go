package demo

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prettyletto/omagen/backend/internal/fsutil"
	"github.com/prettyletto/omagen/backend/internal/session"
	"github.com/prettyletto/omagen/backend/internal/testenv"
)

func TestOpenRejectsPendingApplyBeforeTouchingDemoWorkspace(t *testing.T) {
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	record := session.Record{
		SessionID:          "demo-session",
		OriginalTheme:      "theme",
		OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/bg"},
		ApplyPhase:         session.ApplyPhasePrepared,
		AppliedTheme:       "theme-name",
		AppliedGeneration:  "generation-1",
		AppliedVariant:     "source",
		AppliedDisplayName: "Theme Name",
		CreatedAt:          time.Now().UTC(),
	}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveActive(session.ActiveRecord{SessionID: record.SessionID, CreatedAt: record.CreatedAt}); err != nil {
		t.Fatal(err)
	}
	service := NewService(store)
	if _, err := service.Open(record.SessionID); !errors.Is(err, session.ErrApplyInProgress) {
		t.Fatalf("error=%v, want ErrApplyInProgress", err)
	}
}

func TestOpenReaderOwnsWorkspaceWithoutLaunchingWindows(t *testing.T) {
	testenv.Isolate(t)
	bin := t.TempDir()
	hyprctl := `#!/bin/sh
if [ "$1" = "-j" ] && [ "$2" = "monitors" ]; then
  printf '%s\n' '[{"name":"fake","width":1920,"height":1080,"x":0,"y":0,"scale":1,"transform":0,"focused":true,"reserved":[0,0,0,0],"activeWorkspace":{"id":1,"name":"1"}}]'
  exit 0
fi
if [ "$1" = "-j" ] && [ "$2" = "clients" ]; then
  printf '%s\n' '[]'
  exit 0
fi
if [ "$1" = "dispatch" ]; then
  exit 0
fi
exit 2
`
	if err := os.WriteFile(filepath.Join(bin, "hyprctl"), []byte(hyprctl), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	record := session.Record{
		SessionID:     "reader-session",
		OriginalTheme: "theme",
		OriginalBackground: session.BackgroundRef{
			Kind: "external",
			Path: "/tmp/bg",
		},
		CreatedAt: time.Now().UTC(),
	}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveActive(session.ActiveRecord{SessionID: record.SessionID, CreatedAt: record.CreatedAt}); err != nil {
		t.Fatal(err)
	}

	result, err := NewService(store).OpenReader(record.SessionID, ModeBar)
	if err != nil {
		t.Fatal(err)
	}
	if result.Mode != ModeBar || result.Workspace != "__omagen_demo_reader-session_bar" {
		t.Fatalf("reader result = %#v", result)
	}
	if len(result.Windows) != 0 {
		t.Fatalf("reader Demo launched windows: %#v", result.Windows)
	}
	state, err := NewService(store).loadState(record.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if state.Mode != ModeBar || state.Workspace != result.Workspace || len(state.Windows) != 0 {
		t.Fatalf("persisted reader state = %#v", state)
	}
}

func TestLoadStateRejectsOversizedStateFile(t *testing.T) {
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(store)
	statePath := service.statePath("oversized-demo")
	if err := os.MkdirAll(filepath.Dir(statePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(statePath, fsutil.MaxStateFileBytes+1); err != nil {
		t.Fatal(err)
	}
	if _, err := service.loadState("oversized-demo"); !errors.Is(err, fsutil.ErrFileTooLarge) {
		t.Fatalf("loadState() error = %v, want ErrFileTooLarge", err)
	}
}

func TestDemoStateCommitRejectsCancellationWonRace(t *testing.T) {
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	record := session.Record{
		SessionID:          "demo-race",
		OriginalTheme:      "theme",
		OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/bg"},
	}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveActive(session.ActiveRecord{SessionID: record.SessionID, CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	if err := store.ClearActive(record.SessionID); err != nil {
		t.Fatal(err)
	}
	state := State{SessionID: record.SessionID, Workspace: "workspace", Windows: map[Slot]string{}}
	if err := NewService(store).saveStateIfActive(state); !errors.Is(err, session.ErrSessionNotActive) {
		t.Fatalf("error=%v, want ErrSessionNotActive", err)
	}
	if _, err := os.Stat(filepath.Join(store.SessionDir(record.SessionID), "demo-state.json")); !os.IsNotExist(err) {
		t.Fatalf("demo state was persisted after cancellation, err=%v", err)
	}
}

func TestSessionTokensRemainUniqueWithinSameMinute(t *testing.T) {
	first := shortID("20260823T025800Z-aaaa1111")
	second := shortID("20260823T025901Z-bbbb2222")
	if first == second {
		t.Fatalf("session tokens collided: %q", first)
	}
	if got := workspacePrefix + first; got == workspacePrefix+second {
		t.Fatalf("Demo workspaces collided: %q", got)
	}
}

func TestReopenDemoCleansWindowsCreatedBeforeCancellation(t *testing.T) {
	testenv.Isolate(t)
	bin := t.TempDir()
	newWindow := filepath.Join(t.TempDir(), "new-window")
	closedWindow := filepath.Join(t.TempDir(), "closed-window")
	counterPath := filepath.Join(t.TempDir(), "dispatch-count")
	hyprctl := `#!/bin/sh
if [ "$1" = "-j" ] && [ "$2" = "monitors" ]; then
  printf '%s\n' '[{"name":"fake","width":1920,"height":1080,"x":0,"y":0,"scale":1,"transform":0,"focused":true,"reserved":[0,0,0,0],"activeWorkspace":{"id":1,"name":"1"}}]'
  exit 0
fi
if [ "$1" = "-j" ] && [ "$2" = "clients" ]; then
  if [ -f "$FAKE_NEW_WINDOW" ] && [ ! -f "$FAKE_CLOSED_WINDOW" ]; then
    printf '%s\n' '[{"address":"editor","class":"org.omagen.demo.reopen-race.editor","initialClass":"org.omagen.demo.reopen-race.editor","title":"","initialTitle":"","pid":100,"workspace":{"id":1,"name":"1"}},{"address":"btop","class":"org.omagen.demo.reopen-race.btop","initialClass":"org.omagen.demo.reopen-race.btop","title":"","initialTitle":"","pid":101,"workspace":{"id":1,"name":"1"}},{"address":"shell","class":"org.omagen.demo.reopen-race.shell","initialClass":"org.omagen.demo.reopen-race.shell","title":"","initialTitle":"","pid":102,"workspace":{"id":1,"name":"1"}},{"address":"new-files","class":"org.omagen.demo.reopen-race.files","initialClass":"org.omagen.demo.reopen-race.files","title":"","initialTitle":"","pid":103,"workspace":{"id":1,"name":"1"}}]'
  else
    printf '%s\n' '[{"address":"editor","class":"org.omagen.demo.reopen-race.editor","initialClass":"org.omagen.demo.reopen-race.editor","title":"","initialTitle":"","pid":100,"workspace":{"id":1,"name":"1"}},{"address":"btop","class":"org.omagen.demo.reopen-race.btop","initialClass":"org.omagen.demo.reopen-race.btop","title":"","initialTitle":"","pid":101,"workspace":{"id":1,"name":"1"}},{"address":"shell","class":"org.omagen.demo.reopen-race.shell","initialClass":"org.omagen.demo.reopen-race.shell","title":"","initialTitle":"org.omagen.demo.reopen-race.shell","pid":102,"workspace":{"id":1,"name":"1"}}]'
  fi
  exit 0
fi
if [ "$1" = "dispatch" ]; then
  expression="$2"
  if printf '%s' "$expression" | /usr/bin/grep -q 'window.move'; then
    count=0
    [ -f "$FAKE_COUNTER" ] && count=$(/bin/cat "$FAKE_COUNTER")
    count=$((count + 1))
    printf '%s\n' "$count" > "$FAKE_COUNTER"
    if [ "$count" -eq "$FAKE_CANCEL_AFTER" ]; then /bin/rm -f "$FAKE_ACTIVE"; fi
  fi
  if printf '%s' "$expression" | /usr/bin/grep -q 'window.close'; then /usr/bin/touch "$FAKE_CLOSED_WINDOW"; fi
  exit 0
fi
exit 2
`
	launcher := `#!/bin/sh
	/usr/bin/touch "$FAKE_NEW_WINDOW"
	/bin/sleep 2
`
	if err := os.WriteFile(filepath.Join(bin, "hyprctl"), []byte(hyprctl), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "omarchy-launch-tui"), []byte(launcher), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("FAKE_NEW_WINDOW", newWindow)
	t.Setenv("FAKE_CLOSED_WINDOW", closedWindow)
	t.Setenv("FAKE_COUNTER", counterPath)
	// Dwindle ownership repair now emits one move per missing-workspace window;
	// geometry is deliberately no longer forced through float/resize/move.
	t.Setenv("FAKE_CANCEL_AFTER", "4")
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	record := session.Record{SessionID: "reopen-race", OriginalTheme: "theme", OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/bg"}}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveActive(session.ActiveRecord{SessionID: record.SessionID, CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_ACTIVE", store.ActivePath())
	service := NewService(store)
	state := State{SessionID: record.SessionID, Workspace: "__omagen_demo_reopen-race", DemoMonitor: "fake", OriginMonitor: "fake", OriginWorkspaceID: 1, OriginWorkspaceName: "1", DemoDir: t.TempDir(), OwnerToken: "reopen-race", Windows: map[Slot]string{SlotEditor: "editor", SlotBtop: "btop", SlotShell: "shell"}}
	if err := service.saveState(state); err != nil {
		t.Fatal(err)
	}
	if _, err := service.reopenDemo(state); err == nil {
		count, _ := os.ReadFile(counterPath)
		t.Fatalf("reopen unexpectedly succeeded after cancellation; dispatches=%s active=%t", count, fileExists(store.ActivePath()))
	}
	clientsAfter, err := exec.Command("hyprctl", "-j", "clients").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(clientsAfter), "new-files") || !fileExists(closedWindow) {
		t.Fatalf("recreated files window survived cancellation: clients=%s closed=%t", clientsAfter, fileExists(closedWindow))
	}
	persisted, err := service.loadState(record.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Windows[SlotFiles] != "" {
		t.Fatalf("recreated window was persisted after cancellation: %#v", persisted.Windows)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

type demoCloseFixture struct {
	store        *session.Store
	service      *Service
	state        State
	sessionDir   string
	demoDir      string
	statePath    string
	dispatchPath string
	clientClosed string
	root         string
}

func newDemoCloseFixture(t *testing.T) *demoCloseFixture {
	t.Helper()
	root := testenv.Isolate(t)
	bin := t.TempDir()
	dispatchPath := filepath.Join(t.TempDir(), "dispatches.log")
	clientClosed := filepath.Join(t.TempDir(), "client-closed")
	hyprctl := `#!/bin/sh
set -eu
if [ "$1" = "-j" ] && [ "$2" = "clients" ]; then
  if [ -n "${FAKE_CLIENT_ADDRESS:-}" ] && [ ! -e "$FAKE_CLIENT_CLOSED" ]; then
    printf '[{"address":"%s"}]\n' "$FAKE_CLIENT_ADDRESS"
  else
    printf '[]\n'
  fi
  exit 0
fi
if [ "$1" = "dispatch" ]; then
  printf '%s\n' "$2" >> "$FAKE_DISPATCH_LOG"
  case "$2" in
    *'window.close'*) /usr/bin/touch "$FAKE_CLIENT_CLOSED" ;;
    *'workspace ='*)
      if [ -n "${FAKE_SWAP_TARGET:-}" ]; then
        /bin/rm -rf -- "$FAKE_SWAP_TARGET"
        /bin/ln -s -- "$FAKE_SWAP_LINK" "$FAKE_SWAP_TARGET"
      fi
      ;;
  esac
  exit 0
fi
exit 2
`
	if err := os.WriteFile(filepath.Join(bin, "hyprctl"), []byte(hyprctl), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_DISPATCH_LOG", dispatchPath)
	t.Setenv("FAKE_CLIENT_CLOSED", clientClosed)
	t.Setenv("FAKE_CLIENT_ADDRESS", "")
	t.Setenv("FAKE_SWAP_TARGET", "")
	t.Setenv("FAKE_SWAP_LINK", "")

	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	const sessionID = "demo-close-session"
	record := session.Record{
		SessionID:          sessionID,
		OriginalTheme:      "theme",
		OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/bg"},
		CreatedAt:          time.Now().UTC(),
	}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	service := NewService(store)
	sessionDir := store.SessionDir(sessionID)
	demoDir := filepath.Join(sessionDir, "demo-scene")
	if err := os.MkdirAll(demoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(demoDir, "owned.txt"), []byte("owned"), 0o644); err != nil {
		t.Fatal(err)
	}
	state := State{
		SessionID:           sessionID,
		Workspace:           "__omagen_demo_test",
		DemoMonitor:         "fake",
		OriginMonitor:       "fake",
		OriginWorkspaceID:   7,
		OriginWorkspaceName: "7",
		DemoDir:             demoDir,
		Windows:             map[Slot]string{},
	}
	if err := service.saveState(state); err != nil {
		t.Fatal(err)
	}
	return &demoCloseFixture{
		store:        store,
		service:      service,
		state:        state,
		sessionDir:   sessionDir,
		demoDir:      demoDir,
		statePath:    service.statePath(sessionID),
		dispatchPath: dispatchPath,
		clientClosed: clientClosed,
		root:         root,
	}
}

func (f *demoCloseFixture) setWindow(t *testing.T) {
	t.Helper()
	f.state.Windows = map[Slot]string{SlotEditor: "window-1"}
	f.state.OwnerToken = "close-test"
	if err := f.service.saveState(f.state); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_CLIENT_ADDRESS", "window-1")
}

func (f *demoCloseFixture) dispatches(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(f.dispatchPath)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (f *demoCloseFixture) requireStateRetained(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(f.statePath); err != nil {
		t.Fatalf("Demo state was not retained: %v", err)
	}
}

func TestCloseRejectsExternalSavedDemoDirBeforeDesktopMutation(t *testing.T) {
	f := newDemoCloseFixture(t)
	externalDir := filepath.Join(f.root, "unrelated")
	if err := os.MkdirAll(externalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(externalDir, "sentinel.txt")
	if err := os.WriteFile(sentinel, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.state.DemoDir = externalDir
	if err := f.service.saveState(f.state); err != nil {
		t.Fatal(err)
	}

	_, err := f.service.Close(f.state.SessionID)
	if err == nil {
		t.Error("Close() accepted a DemoDir outside the session-owned directory")
	}
	if got, readErr := os.ReadFile(sentinel); readErr != nil || string(got) != "keep me" {
		t.Errorf("external sentinel changed: data=%q err=%v", got, readErr)
	}
	if got := f.dispatches(t); got != "" {
		t.Errorf("desktop actions ran before ownership rejection: %s", got)
	}
	f.requireStateRetained(t)
}

func TestCloseRejectsMalformedAndSiblingSavedDemoPaths(t *testing.T) {
	cases := []struct {
		name    string
		demoDir string
	}{
		{name: "empty", demoDir: ""},
		{name: "relative", demoDir: "relative-missing-demo-scene"},
		{name: "sibling", demoDir: filepath.Join("..", "other-session", "demo-scene")},
		{name: "other absolute path", demoDir: filepath.Join("/tmp", "other-session", "demo-scene")},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newDemoCloseFixture(t)
			f.state.DemoDir = testCase.demoDir
			if err := f.service.saveState(f.state); err != nil {
				t.Fatal(err)
			}
			if _, err := f.service.Close(f.state.SessionID); err == nil {
				t.Errorf("Close() accepted malformed or unrelated DemoDir %q", testCase.demoDir)
			}
			if got := f.dispatches(t); got != "" {
				t.Errorf("desktop actions ran before ownership rejection: %s", got)
			}
			f.requireStateRetained(t)
		})
	}
}

func TestCloseRejectsSymlinkedSessionAndDemoPaths(t *testing.T) {
	t.Run("demo directory symlink", func(t *testing.T) {
		f := newDemoCloseFixture(t)
		externalDir := filepath.Join(f.root, "external-demo")
		if err := os.MkdirAll(externalDir, 0o755); err != nil {
			t.Fatal(err)
		}
		sentinel := filepath.Join(externalDir, "sentinel.txt")
		if err := os.WriteFile(sentinel, []byte("keep me"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(f.demoDir); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(externalDir, f.demoDir); err != nil {
			t.Fatal(err)
		}

		if _, err := f.service.Close(f.state.SessionID); err == nil {
			t.Error("Close() accepted a symlinked Demo directory")
		}
		if got, readErr := os.ReadFile(sentinel); readErr != nil || string(got) != "keep me" {
			t.Errorf("external sentinel changed: data=%q err=%v", got, readErr)
		}
		if got := f.dispatches(t); got != "" {
			t.Errorf("desktop actions ran before symlink rejection: %s", got)
		}
		f.requireStateRetained(t)
	})

	t.Run("session directory symlink", func(t *testing.T) {
		f := newDemoCloseFixture(t)
		movedSession := filepath.Join(f.root, "moved-session")
		if err := os.Rename(f.sessionDir, movedSession); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(movedSession, f.sessionDir); err != nil {
			t.Fatal(err)
		}

		if _, err := f.service.Close(f.state.SessionID); err == nil {
			t.Error("Close() accepted a symlinked session directory")
		}
		if got := f.dispatches(t); got != "" {
			t.Errorf("desktop actions ran before symlink rejection: %s", got)
		}
		if got, readErr := os.ReadFile(filepath.Join(movedSession, "demo-scene", "owned.txt")); readErr != nil || string(got) != "owned" {
			t.Errorf("external session Demo resource changed: data=%q err=%v", got, readErr)
		}
		f.requireStateRetained(t)
	})
}

func TestCloseStopsAndRetainsStateWhenDemoEntryChangesAfterDesktopActions(t *testing.T) {
	f := newDemoCloseFixture(t)
	if _, exists, err := f.store.LoadActive(); err != nil || exists {
		t.Fatalf("test fixture must represent a missing-marker orphan: exists=%t err=%v", exists, err)
	}
	candidates, err := f.store.ListOrphanCandidates()
	if err != nil || len(candidates) != 1 || candidates[0].SessionID != f.state.SessionID {
		t.Fatalf("test fixture orphan candidates=%#v err=%v", candidates, err)
	}
	f.setWindow(t)
	externalDir := filepath.Join(f.root, "external-demo")
	if err := os.MkdirAll(externalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(externalDir, "sentinel.txt")
	if err := os.WriteFile(sentinel, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SWAP_TARGET", f.demoDir)
	t.Setenv("FAKE_SWAP_LINK", externalDir)

	_, err = f.service.Close(f.state.SessionID)
	if err == nil {
		t.Fatal("Close() succeeded after the Demo directory was replaced")
	}
	for _, completed := range []string{"windows closed", "workspace restored", "state retained"} {
		if !strings.Contains(strings.ToLower(err.Error()), completed) {
			t.Errorf("Close() error %q does not report %q", err, completed)
		}
	}
	if got, readErr := os.ReadFile(sentinel); readErr != nil || string(got) != "keep me" {
		t.Errorf("external sentinel changed: data=%q err=%v", got, readErr)
	}
	f.requireStateRetained(t)
	if got := f.dispatches(t); !strings.Contains(got, "window.close") || !strings.Contains(got, "workspace =") {
		t.Errorf("expected windows and workspace to finish before the identity error, dispatches=%s", got)
	}
}

func TestClosePreservesValidCleanupAndMissingStateBehavior(t *testing.T) {
	t.Run("valid Demo", func(t *testing.T) {
		f := newDemoCloseFixture(t)
		f.setWindow(t)
		result, err := f.service.Close(f.state.SessionID)
		if err != nil {
			t.Fatal(err)
		}
		if !result.OK || !result.Closed {
			t.Fatalf("Close() result = %#v, want successful closed result", result)
		}
		if _, err := os.Stat(f.demoDir); !os.IsNotExist(err) {
			t.Errorf("owned Demo directory remains, err=%v", err)
		}
		if _, err := os.Stat(f.statePath); !os.IsNotExist(err) {
			t.Errorf("Demo state remains, err=%v", err)
		}
		dispatches := f.dispatches(t)
		if !strings.Contains(dispatches, "window.close") || !strings.Contains(dispatches, "workspace =") {
			t.Errorf("normal close did not close and restore the workspace: %s", dispatches)
		}
	})

	t.Run("Demo directory already absent", func(t *testing.T) {
		f := newDemoCloseFixture(t)
		if err := os.RemoveAll(f.demoDir); err != nil {
			t.Fatal(err)
		}
		result, err := f.service.Close(f.state.SessionID)
		if err != nil {
			t.Fatal(err)
		}
		if !result.OK || !result.Closed {
			t.Fatalf("Close() result = %#v, want successful closed result", result)
		}
		if _, err := os.Stat(f.statePath); !os.IsNotExist(err) {
			t.Errorf("Demo state remains, err=%v", err)
		}
	})

	t.Run("missing record", func(t *testing.T) {
		f := newDemoCloseFixture(t)
		result, err := f.service.Close("no-demo-record")
		if err != nil {
			t.Fatal(err)
		}
		if !result.OK || result.Closed {
			t.Fatalf("Close() result = %#v, want successful no-op", result)
		}
		if got := f.dispatches(t); got != "" {
			t.Errorf("desktop actions ran for missing state: %s", got)
		}
	})
}

func TestCloseUsesSelectedLegacySessionDirectory(t *testing.T) {
	f := newDemoCloseFixture(t)
	legacyDir := filepath.Join(os.Getenv("XDG_CACHE_HOME"), "omagen", "sessions", f.state.SessionID)
	if err := os.MkdirAll(filepath.Dir(legacyDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(f.sessionDir, legacyDir); err != nil {
		t.Fatal(err)
	}
	f.sessionDir = legacyDir
	f.demoDir = filepath.Join(legacyDir, "demo-scene")
	f.state.DemoDir = f.demoDir
	f.statePath = filepath.Join(legacyDir, "demo-state.json")
	if err := f.service.saveState(f.state); err != nil {
		t.Fatal(err)
	}

	result, err := f.service.Close(f.state.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if !result.OK || !result.Closed {
		t.Fatalf("Close() result = %#v, want successful closed result", result)
	}
	if _, err := os.Stat(f.demoDir); !os.IsNotExist(err) {
		t.Errorf("legacy Demo directory remains, err=%v", err)
	}
}
