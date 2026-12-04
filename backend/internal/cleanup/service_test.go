package cleanup

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/prettyletto/omagen/backend/internal/session"
	"github.com/prettyletto/omagen/backend/internal/testenv"
)

func cleanupFixture(t *testing.T) (*session.Store, string) {
	t.Helper()
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	themes := filepath.Join(t.TempDir(), "themes")
	if err := os.MkdirAll(themes, 0o755); err != nil {
		t.Fatal(err)
	}
	return store, themes
}

func TestCleanupPreservesOrphanSessionAndOwnedResources(t *testing.T) {
	store, themes := cleanupFixture(t)
	record := cleanupRecord("orphan-session")
	record.ApplyPhase = session.ApplyPhasePrepared
	record.AppliedTheme = "new-theme"
	record.AppliedGeneration = "generation-1"
	record.AppliedVariant = "source"
	record.AppliedDisplayName = "New Theme"
	record.AppliedBackup = "replacement-backup"
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	root := store.SessionDir(record.SessionID)
	for path, contents := range map[string]string{
		filepath.Join(root, "demo-state.json"):                                         `{"session_id":"orphan-session","windows":[41]}`,
		filepath.Join(root, "demo-scene", "wallpaper.png"):                             "demo bytes",
		filepath.Join(root, "replacement-backup", "colors.toml"):                       "backup bytes",
		filepath.Join(root, "apply-staging", ".omagen-owner"):                          "orphan-session\n",
		filepath.Join(root, "apply-staging", "colors.toml"):                            "staged bytes",
		filepath.Join(store.StateRoot(), "protocol", record.SessionID, "events.jsonl"): "protocol bytes",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	applyTemp := filepath.Join(themes, ".omagen-apply-orphan.tmp")
	if err := os.MkdirAll(applyTemp, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(applyTemp, ".omagen-owner"), []byte(record.SessionID+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(themes, previewPrefix+record.SessionID+"-source")
	if err := os.Symlink(filepath.Join(root, "demo-scene"), alias); err != nil {
		t.Fatal(err)
	}
	userResource := filepath.Join(themes, "user-created")
	if err := os.MkdirAll(userResource, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(userResource, "keep.txt"), []byte("user bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	tracked := []string{store.Root(), filepath.Join(store.StateRoot(), "protocol"), themes}
	before := snapshotTrees(t, tracked...)
	result, err := NewService(store, themes).Run()
	if err != nil {
		t.Fatal(err)
	}
	if !result.RecoveryRequired || len(result.OrphanCandidates) != 1 || result.OrphanCandidates[0].SessionID != record.SessionID {
		t.Fatalf("cleanup did not report orphan recovery: %#v", result)
	}
	if result.PreviewAliasesRemoved != 0 || result.TempDirsRemoved != 0 || result.DemoDirsRemoved != 0 || result.SessionDirsRemoved != 0 {
		t.Fatalf("cleanup removed orphan resources: %#v", result)
	}
	after := snapshotTrees(t, tracked...)
	if !equalStringMaps(before, after) {
		t.Fatalf("cleanup changed orphan or user resources:\nbefore=%#v\nafter=%#v", before, after)
	}
}

func TestCleanupCorruptMarkerFailsBeforeAnyMutation(t *testing.T) {
	store, themes := cleanupFixture(t)
	record := cleanupRecord("corrupt-marker-orphan")
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(store.SessionDir(record.SessionID), "session.json")
	if err := os.WriteFile(filepath.Join(store.SessionDir(record.SessionID), "keep.bin"), []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.ActivePath(), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	tracked := []string{store.Root(), filepath.Join(store.StateRoot(), "protocol"), themes}
	before := snapshotTrees(t, tracked...)
	markerBefore, err := os.ReadFile(store.ActivePath())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewService(store, themes).Run(); !errors.Is(err, session.ErrActiveSessionCorrupt) {
		t.Fatalf("cleanup error = %v, want ErrActiveSessionCorrupt", err)
	}
	after := snapshotTrees(t, tracked...)
	markerAfter, err := os.ReadFile(store.ActivePath())
	if err != nil {
		t.Fatal(err)
	}
	if !equalStringMaps(before, after) || string(markerAfter) != string(markerBefore) {
		t.Fatalf("cleanup changed data despite corrupt marker: before=%#v after=%#v marker=%q", before, after, markerAfter)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("session record disappeared: %v", err)
	}
}

func snapshotTrees(t *testing.T, roots ...string) map[string]string {
	t.Helper()
	result := map[string]string{}
	for _, root := range roots {
		if _, err := os.Lstat(root); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			key := filepath.Join(root, rel)
			info, err := os.Lstat(path)
			if err != nil {
				return err
			}
			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(path)
				if err != nil {
					return err
				}
				result[key] = "symlink:" + target
			} else if info.IsDir() {
				result[key] = "directory"
			} else {
				contents, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				result[key] = "file:" + string(contents)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return result
}

func equalStringMaps(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}

func cleanupRecord(id string) session.Record {
	return session.Record{SessionID: id, OriginalTheme: "old", OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/bg.png"}, CreatedAt: time.Now().UTC()}
}

func TestCleanupNeverTouchesActiveSession(t *testing.T) {
	store, themes := cleanupFixture(t)
	record := cleanupRecord("active-session")
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveActive(session.ActiveRecord{SessionID: record.SessionID, CreatedAt: record.CreatedAt}); err != nil {
		t.Fatal(err)
	}
	root := store.SessionDir(record.SessionID)
	if err := os.MkdirAll(filepath.Join(root, "demo-scene", ".tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(themes, previewPrefix+record.SessionID+"-source")
	if err := os.Symlink(filepath.Join(root, "demo-scene"), alias); err != nil {
		t.Fatal(err)
	}
	result, err := NewService(store, themes).Run()
	if err != nil {
		t.Fatal(err)
	}
	if result.ActiveSession != record.SessionID || result.SessionDirsRemoved != 0 || result.PreviewAliasesRemoved != 0 {
		t.Fatalf("active cleanup result=%#v", result)
	}
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("active session removed: %v", err)
	}
	if _, err := os.Lstat(alias); err != nil {
		t.Fatalf("active alias removed: %v", err)
	}
}

func TestCleanupRemovesInactiveOwnedResourcesAndIsIdempotent(t *testing.T) {
	store, themes := cleanupFixture(t)
	active := cleanupRecord("active-session")
	if err := store.Save(active); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveActive(session.ActiveRecord{SessionID: active.SessionID, CreatedAt: active.CreatedAt}); err != nil {
		t.Fatal(err)
	}
	record := cleanupRecord("stale-session")
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	root := store.SessionDir(record.SessionID)
	if err := os.MkdirAll(filepath.Join(root, "demo-scene", ".generation.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(themes, previewPrefix+record.SessionID+"-source")
	if err := os.Symlink(filepath.Join(root, "demo-scene"), alias); err != nil {
		t.Fatal(err)
	}
	permanentLike := filepath.Join(themes, previewPrefix+"user-owned")
	if err := os.MkdirAll(permanentLike, 0o755); err != nil {
		t.Fatal(err)
	}
	temp := filepath.Join(themes, ".omagen-apply-test.tmp")
	if err := os.MkdirAll(temp, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(temp, ".omagen-owner"), []byte(record.SessionID+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	service := NewService(store, themes)
	result, err := service.Run()
	if err != nil {
		t.Fatal(err)
	}
	if result.ActiveSession != active.SessionID || result.PreviewAliasesRemoved != 1 || result.SessionDirsRemoved != 1 || result.TempDirsRemoved < 1 {
		t.Fatalf("stale cleanup result=%#v", result)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("stale session remains: %v", err)
	}
	if _, err := os.Lstat(alias); !os.IsNotExist(err) {
		t.Fatalf("stale alias remains: %v", err)
	}
	if _, err := os.Stat(permanentLike); err != nil {
		t.Fatalf("ordinary user directory removed: %v", err)
	}
	second, err := service.Run()
	if err != nil {
		t.Fatal(err)
	}
	if second.PreviewAliasesRemoved != 0 || second.TempDirsRemoved != 0 || second.DemoDirsRemoved != 0 || second.SessionDirsRemoved != 0 {
		t.Fatalf("second cleanup was not idempotent: %#v", second)
	}
}

func TestCleanupLeavesUnknownSessionDirectory(t *testing.T) {
	store, themes := cleanupFixture(t)
	unknown := filepath.Join(store.Root(), "not-a-session")
	if err := os.MkdirAll(unknown, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := NewService(store, themes).Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(unknown); err != nil {
		t.Fatalf("unknown directory was removed: %v", err)
	}
}
