package session

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prettyletto/omagen/backend/internal/barprofile"
)

func TestStatusReportsOrphansAndBeginPreservesThem(t *testing.T) {
	s := testStore(t)
	first := testRecord("orphan-first")
	second := testRecord("orphan-second")
	for _, record := range []Record{first, second} {
		if err := s.Save(record); err != nil {
			t.Fatal(err)
		}
	}
	service := NewService(s, &fakeOmarchy{theme: "theme", background: BackgroundRef{Kind: "theme", Path: "bg.png"}})

	status, err := service.Status()
	if err != nil {
		t.Fatal(err)
	}
	if status.Active || status.Recoverable || !status.RecoveryRequired || len(status.OrphanCandidates) != 2 {
		t.Fatalf("orphan status = %#v", status)
	}
	if status.OrphanCandidates[0].SessionID != first.SessionID || status.OrphanCandidates[1].SessionID != second.SessionID {
		t.Fatalf("status candidates = %#v", status.OrphanCandidates)
	}
	if _, err := os.Stat(s.ActivePath()); !os.IsNotExist(err) {
		t.Fatalf("status created an active marker: %v", err)
	}

	if _, err := service.Begin(); !errors.Is(err, ErrOrphanRecoveryRequired) {
		t.Fatalf("Begin() error = %v, want ErrOrphanRecoveryRequired", err)
	}
	if _, err := os.Stat(s.ActivePath()); !os.IsNotExist(err) {
		t.Fatalf("rejected Begin created an active marker: %v", err)
	}
	if _, err := s.Load(first.SessionID); err != nil {
		t.Fatalf("first orphan removed by Begin: %v", err)
	}
	if _, err := s.Load(second.SessionID); err != nil {
		t.Fatalf("second orphan removed by Begin: %v", err)
	}
}

func TestStatusAndBeginFailClosedOnCorruptMarker(t *testing.T) {
	s := testStore(t)
	record := testRecord("orphan-corrupt-marker")
	if err := s.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.ActivePath(), []byte("{corrupt marker"), 0o600); err != nil {
		t.Fatal(err)
	}
	markerBefore, err := os.ReadFile(s.ActivePath())
	if err != nil {
		t.Fatal(err)
	}
	recordPath := filepath.Join(s.SessionDir(record.SessionID), "session.json")
	recordBefore, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(s, &fakeOmarchy{theme: "theme", background: BackgroundRef{Kind: "theme", Path: "bg.png"}})
	if _, err := service.Status(); !errors.Is(err, ErrActiveSessionCorrupt) {
		t.Fatalf("Status() error = %v, want ErrActiveSessionCorrupt", err)
	}
	if _, err := service.Begin(); !errors.Is(err, ErrActiveSessionCorrupt) {
		t.Fatalf("Begin() error = %v, want ErrActiveSessionCorrupt", err)
	}
	markerAfter, err := os.ReadFile(s.ActivePath())
	if err != nil {
		t.Fatal(err)
	}
	recordAfter, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(markerAfter) != string(markerBefore) || string(recordAfter) != string(recordBefore) {
		t.Fatal("status or Begin changed corrupt marker or session record")
	}
}

func TestCancelCannotBypassExplicitOrphanRecovery(t *testing.T) {
	s := testStore(t)
	record := testRecord("orphan-cancel")
	if err := s.Save(record); err != nil {
		t.Fatal(err)
	}
	fake := &fakeOmarchy{theme: "changed", background: BackgroundRef{Kind: "external", Path: "/tmp/changed.png"}}
	err := NewService(s, fake).Cancel(record.SessionID)
	if !errors.Is(err, ErrOrphanRecoveryRequired) {
		t.Fatalf("Cancel() error = %v, want ErrOrphanRecoveryRequired", err)
	}
	if fake.restoredTheme != "" || fake.restoredBackground.Path != "" {
		t.Fatalf("Cancel restored baseline before explicit recovery: %#v", fake)
	}
	if _, err := s.Load(record.SessionID); err != nil {
		t.Fatalf("Cancel removed orphan record: %v", err)
	}
	if _, exists, err := s.LoadActive(); err != nil || exists {
		t.Fatalf("Cancel created active marker: exists=%t err=%v", exists, err)
	}
}

type fakeOmarchy struct {
	theme                                                          string
	background                                                     BackgroundRef
	themeErr, backgroundErr, restoreThemeErr, restoreBackgroundErr error
	restoredTheme                                                  string
	restoredDir                                                    string
	restoredBackground                                             BackgroundRef
	keepThemeAfterRestore                                          bool
	keepBackgroundAfterRestore                                     bool
}

func (f *fakeOmarchy) CurrentTheme() (string, error) { return f.theme, f.themeErr }
func (f *fakeOmarchy) CurrentBackground() (BackgroundRef, error) {
	return f.background, f.backgroundErr
}
func (f *fakeOmarchy) RestoreThemeFast(theme, dir string) error {
	f.restoredTheme, f.restoredDir = theme, dir
	if f.restoreThemeErr == nil && !f.keepThemeAfterRestore {
		f.theme = theme
	}
	return f.restoreThemeErr
}
func (f *fakeOmarchy) RestoreBackground(background BackgroundRef) error {
	f.restoredBackground = background
	if f.restoreBackgroundErr == nil && !f.keepBackgroundAfterRestore {
		f.background = background
	}
	return f.restoreBackgroundErr
}

func TestServiceBeginAndCancel(t *testing.T) {
	s := testStore(t)
	fake := &fakeOmarchy{theme: "theme", background: BackgroundRef{Kind: "theme", Path: "bg.png"}}
	svc := NewService(s, fake)
	begin, err := svc.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if begin.OriginalTheme != "theme" || begin.SessionID == "" {
		t.Fatalf("bad begin result: %#v", begin)
	}
	if err := svc.Cancel(begin.SessionID); err != nil {
		t.Fatal(err)
	}
	if fake.restoredTheme != "theme" || fake.restoredBackground.Path != "bg.png" {
		t.Fatalf("restore calls missing: %#v", fake)
	}
	if _, err := s.Load(begin.SessionID); err == nil {
		t.Fatal("session was not deleted")
	}
}

func TestServiceBeginPersistsLookFeelAndTerminalIntent(t *testing.T) {
	s := testStore(t)
	fake := &fakeOmarchy{theme: "theme", background: BackgroundRef{Kind: "theme", Path: "bg.png"}}
	lookFeel := LookFeelDocument{SchemaVersion: 1, Preset: "glass-blur", PresetRevision: 1, Customized: map[string]bool{"window": false, "shell": false, "bar": true, "animations": false, "terminal": false}}
	terminal := TerminalTranslucency{SchemaVersion: 1, Mode: "preset", Opacity: 0.82, CellMode: "background"}
	begin, err := NewService(s, fake).Begin(DefaultShellStyle(), DefaultDesktopStyle(), DefaultBarStyle(), DefaultAnimationsStyle(), lookFeel, terminal)
	if err != nil {
		t.Fatal(err)
	}
	record, err := s.Load(begin.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if record.LookFeel.Preset != "glass-blur" || !record.LookFeel.Customized["bar"] {
		t.Fatalf("Look & Feel metadata was not persisted: %#v", record.LookFeel)
	}
	if record.TerminalTranslucency.Mode != "preset" || record.TerminalTranslucency.Opacity != 0.82 {
		t.Fatalf("terminal intent was not persisted: %#v", record.TerminalTranslucency)
	}
	if err := NewService(s, fake).Cancel(begin.SessionID); err != nil {
		t.Fatal(err)
	}
}

func TestServiceRestoresThemeBoundBarSnapshot(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, "shell.json")
	original := []byte("{\n  \"version\": 1,\n  \"bar\": {\"layout\": {\"left\": [{\"id\": \"user.widget\", \"future\": true}]}}\n}\n")
	if err := os.WriteFile(config, original, 0o640); err != nil {
		t.Fatal(err)
	}
	barStore := barprofile.NewStoreAt(config, filepath.Join(root, "bar-state"))
	fake := &fakeOmarchy{theme: "theme", background: BackgroundRef{Kind: "theme", Path: "bg.png"}}
	service := NewService(testStore(t), fake, barStore)
	begin, err := service.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if begin.BarSnapshot == nil || begin.BarSnapshot.ConfigSHA256 == "" {
		t.Fatalf("bar snapshot missing: %#v", begin.BarSnapshot)
	}
	if err := os.WriteFile(config, []byte("{\"bar\":{\"id\":\"pretty.theme.bar\"}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := service.Cancel(begin.SessionID); err != nil {
		t.Fatal(err)
	}
	restored, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if string(restored) != string(original) {
		t.Fatalf("bar snapshot was not restored:\nwant %q\ngot  %q", original, restored)
	}
}

func TestServiceBeginNormalizesDesktopStyleDefaultsBeforeValidation(t *testing.T) {
	s := testStore(t)
	fake := &fakeOmarchy{theme: "theme", background: BackgroundRef{Kind: "theme", Path: "bg.png"}}
	svc := NewService(s, fake)

	begin, err := svc.Begin(
		DefaultShellStyle(),
		DesktopStyle{BorderStyle: "solid", BorderSize: -1, BorderSizeMode: "default", Shape: "native", Spacing: "native", Depth: "native", Inactive: "native"},
		DefaultBarStyle(),
	)
	if err != nil {
		t.Fatalf("default desktop style was rejected: %v", err)
	}
	if begin.DesktopStyle.BorderSpeed != 36 || begin.DesktopStyle.BorderSize != -1 || begin.DesktopStyle.BorderSizeMode != "default" {
		t.Fatalf("desktop speed was not normalized: %#v", begin.DesktopStyle)
	}
	if err := svc.Cancel(begin.SessionID); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeDesktopStyleMigratesLegacyBackdropBlur(t *testing.T) {
	style := NormalizeDesktopStyle(DesktopStyle{
		BorderStyle: "solid", BorderSize: -1, BorderSizeMode: "default", BorderSpeed: 36,
		Shape: "native", Spacing: "native", Depth: "native", Inactive: "blur",
	})
	if style.Inactive != "frosted_balanced" {
		t.Fatalf("legacy blur was not migrated to the balanced frosted profile: %#v", style)
	}
	if !style.Valid() {
		t.Fatalf("migrated frosted profile is not valid: %#v", style)
	}
}

func TestCancelAfterRegenerationRestoresInitialBaseline(t *testing.T) {
	s := testStore(t)
	record := testRecord("regenerated")
	if err := s.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveActive(ActiveRecord{SessionID: record.SessionID, CreatedAt: record.CreatedAt}); err != nil {
		t.Fatal(err)
	}

	updated := record
	updated.SourceImage = "/tmp/reconfigured.png"
	updated.GenerationID = "generation-2"
	updated.PreviewVariant = "vibrant"
	updated.ExtraConfigs = true
	updated.ShellStyle = ShellStyle{Surface: "accent", Detail: "edge", Tooltip: "accent", Notifications: "accent"}
	updated.DesktopStyle = DesktopStyle{BorderStyle: "spin", BorderSize: 4, Shape: "rounded", Spacing: "airy", Depth: "shadow", Inactive: "blur"}
	updated.BarStyle = BarStyle{Surface: "accent", Density: "compact", Attention: "accent", Form: "docked", Visibility: "islands"}
	if err := s.Save(updated); err != nil {
		t.Fatal(err)
	}

	fake := &fakeOmarchy{
		theme:      "omagen-preview-regenerated-vibrant",
		background: BackgroundRef{Kind: "external", Path: "/tmp/reconfigured.png"},
	}
	if err := NewService(s, fake).Cancel(record.SessionID); err != nil {
		t.Fatal(err)
	}
	if fake.restoredTheme != record.OriginalTheme || fake.restoredBackground != record.OriginalBackground {
		t.Fatalf("cancel restored the latest preview instead of the initial baseline: %#v", fake)
	}
	if _, exists, err := s.LoadActive(); err != nil || exists {
		t.Fatalf("cancel did not return to state zero: exists=%t err=%v", exists, err)
	}
	if _, err := s.Load(record.SessionID); err == nil {
		t.Fatal("cancel left the durable session behind")
	}
}

func TestCancelCommittedApplyOnlyFinishesCleanup(t *testing.T) {
	s := testStore(t)
	fake := &fakeOmarchy{theme: "permanent", background: BackgroundRef{Kind: "external", Path: "/tmp/permanent.png"}}
	record := testRecord("committed")
	record.ApplyPhase = ApplyPhaseCommitted
	record.AppliedTheme = "permanent"
	record.AppliedGeneration = "generation-1"
	record.AppliedVariant = "source"
	record.AppliedDisplayName = "Permanent"
	if err := s.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveActive(ActiveRecord{SessionID: record.SessionID, CreatedAt: record.CreatedAt}); err != nil {
		t.Fatal(err)
	}
	if err := NewService(s, fake).Cancel(record.SessionID); err != nil {
		t.Fatal(err)
	}
	if fake.restoredTheme != "" || fake.restoredBackground.Path != "" {
		t.Fatalf("committed apply was rolled back: %#v", fake)
	}
	if _, exists, err := s.LoadActive(); err != nil || exists {
		t.Fatalf("active marker remains: exists=%t err=%v", exists, err)
	}
}

func TestServiceErrors(t *testing.T) {
	cases := []struct {
		name  string
		fake  *fakeOmarchy
		begin bool
		want  string
	}{
		{"theme", &fakeOmarchy{themeErr: errTest}, true, "read current theme"},
		{"background", &fakeOmarchy{theme: "x", backgroundErr: errTest}, true, "read current background"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewService(testStore(t), tc.fake).Begin()
			if err == nil || !contains(err.Error(), tc.want) {
				t.Fatalf("error = %v", err)
			}
		})
	}
	s := testStore(t)
	fake := &fakeOmarchy{restoreThemeErr: errTest}
	if err := NewService(s, fake).Cancel("missing"); err != nil {
		t.Fatalf("missing inactive session should be idempotent: %v", err)
	}
	record := testRecord("id")
	if err := s.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveActive(ActiveRecord{SessionID: record.SessionID, CreatedAt: record.CreatedAt}); err != nil {
		t.Fatal(err)
	}
	if err := NewService(s, fake).Cancel("id"); err == nil || !contains(err.Error(), "restore theme") {
		t.Fatalf("error = %v", err)
	}
	fake.restoreThemeErr = nil
	fake.restoreBackgroundErr = errTest
	if err := NewService(s, fake).Cancel("id"); err == nil || !contains(err.Error(), "restore background") {
		t.Fatalf("error = %v", err)
	}
	fake.restoreBackgroundErr = nil
	if err := NewService(s, fake).Cancel("id"); err != nil {
		t.Fatalf("retry cancel = %v", err)
	}
}

func TestCancelVerificationFailuresKeepSessionActive(t *testing.T) {
	t.Run("theme", func(t *testing.T) {
		s := testStore(t)
		record := testRecord("verify-theme")
		if err := s.Save(record); err != nil {
			t.Fatal(err)
		}
		if err := s.SaveActive(ActiveRecord{SessionID: record.SessionID, CreatedAt: record.CreatedAt}); err != nil {
			t.Fatal(err)
		}
		fake := &fakeOmarchy{theme: "different", keepThemeAfterRestore: true}
		if err := NewService(s, fake).Cancel(record.SessionID); err == nil || !contains(err.Error(), "got") {
			t.Fatalf("expected theme verification error, got %v", err)
		}
		if _, exists, err := s.LoadActive(); err != nil || !exists {
			t.Fatalf("active marker changed: exists=%t err=%v", exists, err)
		}
	})

	t.Run("background", func(t *testing.T) {
		s := testStore(t)
		record := testRecord("verify-background")
		if err := s.Save(record); err != nil {
			t.Fatal(err)
		}
		if err := s.SaveActive(ActiveRecord{SessionID: record.SessionID, CreatedAt: record.CreatedAt}); err != nil {
			t.Fatal(err)
		}
		fake := &fakeOmarchy{theme: record.OriginalTheme, background: BackgroundRef{Kind: "external", Path: "/different"}, keepBackgroundAfterRestore: true}
		if err := NewService(s, fake).Cancel(record.SessionID); err == nil || !contains(err.Error(), "got") {
			t.Fatalf("expected background verification error, got %v", err)
		}
		if _, exists, err := s.LoadActive(); err != nil || !exists {
			t.Fatalf("active marker changed: exists=%t err=%v", exists, err)
		}
	})
}

var errTest = &testError{}

type testError struct{}

func (*testError) Error() string  { return "test error" }
func contains(s, sub string) bool { return strings.Contains(s, sub) }
