package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prettyletto/omagen/backend/internal/apply"
	"github.com/prettyletto/omagen/backend/internal/barprofile"
	"github.com/prettyletto/omagen/backend/internal/demo"
	"github.com/prettyletto/omagen/backend/internal/generation"
	"github.com/prettyletto/omagen/backend/internal/lookfeel"
	omagenruntime "github.com/prettyletto/omagen/backend/internal/runtime"
	"github.com/prettyletto/omagen/backend/internal/session"
	"github.com/prettyletto/omagen/backend/internal/settings"
	"github.com/prettyletto/omagen/backend/internal/testenv"
)

func TestRunCommandValidation(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		code    int
		message string
	}{
		{nil, 2, "missing command"}, {[]string{"unknown"}, 2, "unknown command"},
		{[]string{"session"}, 2, "missing session subcommand"}, {[]string{"session", "unknown"}, 2, "unknown session subcommand"},
		{[]string{"session", "cancel"}, 2, "usage:"}, {[]string{"generate"}, 2, "usage:"}, {[]string{"look-feel"}, 2, "usage:"},
	} {
		t.Run(strings.Join(tc.args, "_"), func(t *testing.T) {
			var out, err bytes.Buffer
			if code := Run(tc.args, &out, &err); code != tc.code || !strings.Contains(err.String(), tc.message) {
				t.Fatalf("code=%d stderr=%q", code, err.String())
			}
		})
	}
}

func TestRunDemoReaderRejectsUnsupportedMode(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"demo", "open-reader", "session-1", "full"}, &out, &errOut); code != 2 {
		t.Fatalf("code=%d stderr=%q, want invalid-usage exit", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "unsupported reader Demo mode") {
		t.Fatalf("stderr=%q", errOut.String())
	}
}

func TestRunLookFeelListAndResolve(t *testing.T) {
	testenv.Isolate(t)
	var out, errOut bytes.Buffer
	if code := Run([]string{"look-feel", "list"}, &out, &errOut); code != 0 {
		t.Fatalf("list code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "glass-blur") || !strings.Contains(out.String(), "omarchy-native") {
		t.Fatalf("catalog output=%q", out.String())
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"look-feel", "resolve", "glass-blur"}, &out, &errOut); code != 0 {
		t.Fatalf("resolve code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"preset":"glass-blur"`) || !strings.Contains(out.String(), `"opacity":0.82`) {
		t.Fatalf("composition output=%q", out.String())
	}
}

func TestRunLookFeelSaveWritesLocalPreset(t *testing.T) {
	testenv.Isolate(t)
	composition, err := lookfeel.Resolve(lookfeel.PresetGlassBlur)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(composition)
	if err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := Run([]string{"look-feel", "save", "My staged glass", string(payload)}, &out, &errOut); code != 0 {
		t.Fatalf("save code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"id":"local-my-staged-glass"`) || !strings.Contains(out.String(), `"local":true`) {
		t.Fatalf("save output=%q", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Run([]string{"look-feel", "list"}, &out, &errOut); code != 0 {
		t.Fatalf("list code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"id":"local-my-staged-glass"`) {
		t.Fatalf("saved preset missing from catalog=%q", out.String())
	}
}

func TestRunLookFeelExportsAndImportsPortableManifest(t *testing.T) {
	testenv.Isolate(t)
	var out, errOut bytes.Buffer
	if code := Run([]string{"look-feel", "export", "nature"}, &out, &errOut); code != 0 {
		t.Fatalf("export code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"kind":"omagen.look-feel.recipe"`) || !strings.Contains(out.String(), `"id":"nature"`) {
		t.Fatalf("manifest output=%q", out.String())
	}
	path := filepath.Join(t.TempDir(), "nature.omagen-recipe.json")
	if err := os.WriteFile(path, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"look-feel", "import", path}, &out, &errOut); code != 0 {
		t.Fatalf("import code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"preset":"nature"`) || !strings.Contains(out.String(), `"curve":"spring"`) {
		t.Fatalf("imported recipe=%q", out.String())
	}
}

func TestParseGenerateArgs(t *testing.T) {
	for _, args := range [][]string{
		{"session", "image", "--harmony", "triadic"},
		{"session", "image", "--harmony=triadic"},
	} {
		request, err := parseGenerateArgs(args)
		if err != nil {
			t.Fatal(err)
		}
		if request.Overrides.ColorTheory.Harmony == nil || string(*request.Overrides.ColorTheory.Harmony) != "triadic" {
			t.Fatalf("got harmony override %#v", request.Overrides.ColorTheory.Harmony)
		}
	}
}

func TestParseGenerateArgsWithConfiguration(t *testing.T) {
	request, err := parseGenerateArgs([]string{
		"session", "image",
		"--shell-style", "accent", "edge", "accent", "native",
		"--desktop-style", "split_top", "2", "rounded", "airy", "shadow", "blur",
		"--bar-style", "accent", "compact", "accent", "docked", "islands",
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.Configuration == nil {
		t.Fatal("configuration was not parsed")
	}
	if request.Configuration.ShellStyle.Surface != "accent" || request.Configuration.DesktopStyle.BorderSize != 2 || request.Configuration.BarStyle.Visibility != "islands" {
		t.Fatalf("unexpected configuration: %#v", request.Configuration)
	}
}

func TestParseGenerateArgsCarriesWindowOpacityWithoutChangingDesktopStyleArity(t *testing.T) {
	request, err := parseGenerateArgs([]string{
		"session", "image",
		"--shell-style", "flat", "native", "native", "native",
		"--desktop-style", "solid", "-1", "default", "native", "native", "native", "native",
		"--window-opacity", "0",
		"--bar-style", "native", "native", "semantic", "continuous", "native",
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.Configuration == nil || request.Configuration.DesktopStyle.WindowOpacity == nil || *request.Configuration.DesktopStyle.WindowOpacity != 0 {
		t.Fatalf("window opacity was not preserved: %#v", request.Configuration)
	}
}

func TestParseGenerateArgsWithLookFeelComposition(t *testing.T) {
	request, err := parseGenerateArgs([]string{"session", "image", "--look-feel", "glass-blur"})
	if err != nil {
		t.Fatal(err)
	}
	if request.Configuration == nil {
		t.Fatal("Look & Feel did not create a generation configuration")
	}
	configuration := request.Configuration
	if configuration.LookFeel.Preset != "glass-blur" || configuration.Terminal.Mode != "preset" || configuration.Terminal.Opacity != 0.82 || configuration.Terminal.CellMode != "painted" {
		t.Fatalf("unexpected Look & Feel configuration: %#v", configuration)
	}
	if configuration.DesktopStyle.Active != "frosted_light" || configuration.ShellStyle.Preset != "glass" || configuration.BarStyle.Spec == nil || configuration.BarStyle.Profile == nil || configuration.BarStyle.Profile.Implementation != barprofile.ImplementationReplacement || configuration.AnimationsStyle.Preset != "smooth" {
		t.Fatalf("composition did not populate all engines: %#v", configuration)
	}
}

func TestParseGenerateArgsWithThemeBarProfile(t *testing.T) {
	profile := `{"schema_version":1,"ownership":"theme-owned","implementation":"replacement","bar":{"id":"pretty.theme.bar"},"behavior":{"form":"dock","visibility":"auto-hide","reveal":"edge","expansion":"hover","workspace":"dots"}}`
	request, err := parseGenerateArgs([]string{
		"session", "image",
		"--shell-style", "flat", "native", "native", "native",
		"--desktop-style", "solid", "-1", "default", "native", "native", "native", "native",
		"--bar-style", "native", "native", "semantic", "continuous", "native",
		"--bar-profile-json", profile,
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.Configuration == nil || request.Configuration.BarStyle.Profile == nil {
		t.Fatalf("profile was not parsed: %#v", request.Configuration)
	}
	if request.Configuration.BarStyle.Profile.Implementation != barprofile.ImplementationReplacement || request.Configuration.BarStyle.Profile.Behavior.Workspace != "dots" {
		t.Fatalf("unexpected profile: %#v", request.Configuration.BarStyle.Profile)
	}
}

func TestParseGenerateArgsWithBarSpecUsesDefaultCompatibilityStyles(t *testing.T) {
	spec := `{"version":2,"engine":"auto","topology":"minimal","position":"top","surface":{"role":"transparent","opacity":0},"geometry":{"density":"compact"},"attention":{"mode":"semantic"},"behavior":{"visibility":"always","exclusive_zone":"reserve"},"motion":{"preset":"native"}}`
	request, err := parseGenerateArgs([]string{"session", "image", "--bar-spec-json", spec})
	if err != nil {
		t.Fatal(err)
	}
	if request.Configuration == nil || request.Configuration.BarStyle.Spec == nil {
		t.Fatalf("bar spec configuration was not parsed: %#v", request.Configuration)
	}
	if request.Configuration.ShellStyle.Surface != "flat" || request.Configuration.DesktopStyle.BorderStyle != "solid" || request.Configuration.BarStyle.Surface != "native" {
		t.Fatalf("compatibility defaults were not applied: %#v", request.Configuration)
	}
}

func TestParseGenerateArgsWithBorderSizeMode(t *testing.T) {
	request, err := parseGenerateArgs([]string{
		"session", "image",
		"--shell-style", "flat", "native", "native", "native",
		"--desktop-style", "solid", "0", "none", "native", "native", "native", "native",
		"--bar-style", "native", "native", "semantic", "continuous", "native",
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.Configuration == nil || request.Configuration.DesktopStyle.BorderSize != 0 || request.Configuration.DesktopStyle.BorderSizeMode != "none" {
		t.Fatalf("explicit none border mode was not parsed: %#v", request.Configuration)
	}
}

func TestParseGenerateArgsRejectsInvalidOptions(t *testing.T) {
	for _, args := range [][]string{
		{"session", "image", "--harmony"},
		{"session", "image", "--harmony", "random"},
		{"session", "image", "--harmony=triadic", "--harmony", "auto"},
		{"session", "image", "--unknown"},
		{"session", "image", "--shell-style", "flat", "native", "native"},
		{"session", "image", "--desktop-style", "solid", "not-a-number", "native", "native", "native", "native"},
		{"session", "image", "--window-opacity", "101"},
	} {
		if _, err := parseGenerateArgs(args); err == nil {
			t.Fatalf("expected args %v to fail", args)
		}
	}
}

func TestParseStudioOptions(t *testing.T) {
	options, err := parseStudioOptions([]string{"--scope", "theme,shell", "--wait", "full", "--run", "terminal", "--allow-trusted-hooks"})
	if err != nil {
		t.Fatal(err)
	}
	if options.Scope != "theme,shell" || options.WaitMode != "full" || options.RetintRun != "terminal" || !options.AllowTrustedHooks {
		t.Fatalf("options=%#v", options)
	}
	if _, err := parseStudioOptions([]string{"--wait", "eventually"}); err == nil {
		t.Fatal("expected invalid wait mode to fail")
	}
	options, err = parseStudioOptions([]string{"--apps", "browser"})
	if err != nil || options.RetintRun != "browser" {
		t.Fatalf("--apps alias was not preserved: options=%#v err=%v", options, err)
	}
}

func TestRunPing(t *testing.T) {
	var out, err bytes.Buffer
	if code := Run([]string{"ping"}, &out, &err); code != 0 {
		t.Fatalf("code=%d err=%q", code, err.String())
	}
	if !strings.Contains(out.String(), `"ok":true`) || !strings.Contains(out.String(), `"version":"`+BackendVersion+`"`) {
		t.Fatalf("output=%q", out.String())
	}
}

func TestRuntimeThemeSetIgnoresSupersededHook(t *testing.T) {
	root := testenv.Isolate(t)
	currentRoot := filepath.Join(root, ".local", "state", "omarchy", "current")
	if err := os.MkdirAll(filepath.Join(currentRoot, "theme"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(currentRoot, "theme.name"), []byte("new-theme\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := Run([]string{"runtime", "theme-set", "old-theme"}, &out, &errOut); code != 0 {
		t.Fatalf("stale hook code=%d stderr=%q", code, errOut.String())
	}
	var result omagenruntime.ThemeSetResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.Superseded || result.Theme != "old-theme" {
		t.Fatalf("stale hook was not reported as superseded: %#v", result)
	}
	if _, err := os.Stat(filepath.Join(root, "state", "omagen", omagenruntime.StateFileName)); !os.IsNotExist(err) {
		t.Fatalf("stale hook mutated runtime state: %v", err)
	}
}

func TestHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(stdout.String(), "image-based Omarchy theme generator") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

func TestHelpAlias(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d", code)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errWrite }

var errWrite = &writeError{}

type writeError struct{}

func (*writeError) Error() string { return "write failed" }

func TestOutputHelpers(t *testing.T) {
	var stderr bytes.Buffer
	if code := writeJSON(failingWriter{}, &stderr, map[string]string{"x": "y"}); code != 1 || !strings.Contains(stderr.String(), "write json") {
		t.Fatal(stderr.String())
	}
	if code := fail(&stderr, 7, "problem %d", 3); code != 7 || !strings.Contains(stderr.String(), "problem 3") {
		t.Fatal(stderr.String())
	}
}

type cliOmarchy struct{}

func (cliOmarchy) ApplyTheme(string, string) error { return nil }
func (cliOmarchy) CurrentTheme() (string, error)   { return "theme", nil }
func (cliOmarchy) CurrentBackground() (session.BackgroundRef, error) {
	return session.BackgroundRef{Kind: "external", Path: "/tmp/bg"}, nil
}
func (cliOmarchy) RestoreThemeFast(string, string) error         { return nil }
func (cliOmarchy) RestoreBackground(session.BackgroundRef) error { return nil }

func TestSessionHandlers(t *testing.T) {
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	service := session.NewService(store, cliOmarchy{})
	var out, stderr bytes.Buffer
	if code := runSessionWithDependencies([]string{"begin"}, service, nil, nil, nil, nil, nil, &out, &stderr); code != 0 {
		t.Fatalf("begin code=%d err=%q", code, stderr.String())
	}
	if code := runSessionWithDependencies([]string{"cancel", "missing"}, service, nil, nil, nil, nil, nil, &out, &stderr); code != 1 {
		t.Fatalf("cancel code=%d", code)
	}
	if code := runGenerate([]string{"too-few"}, nil, &out, &stderr); code != 2 {
		t.Fatalf("generate code=%d", code)
	}
}

func TestSessionStatusExposesOrphansAndBeginRejectsThem(t *testing.T) {
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	record := session.Record{
		SessionID:          "orphan-session",
		OriginalTheme:      "old",
		OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/bg.png"},
		CreatedAt:          time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC),
	}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	service := session.NewService(store, cliOmarchy{})
	var out, stderr bytes.Buffer
	if code := runSessionWithDependencies([]string{"status"}, service, nil, nil, nil, nil, nil, &out, &stderr); code != 0 {
		t.Fatalf("status code=%d stderr=%q", code, stderr.String())
	}
	var status map[string]any
	if err := json.Unmarshal(out.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status["active"] != false || status["recoverable"] != false || status["recovery_required"] != true {
		t.Fatalf("status fields=%#v", status)
	}
	candidates, ok := status["orphan_candidates"].([]any)
	if !ok || len(candidates) != 1 {
		t.Fatalf("orphan candidates=%#v", status["orphan_candidates"])
	}
	candidate, ok := candidates[0].(map[string]any)
	if !ok || candidate["session_id"] != record.SessionID || candidate["workflow"] != "generate" || candidate["apply_phase"] != "none" {
		t.Fatalf("candidate=%#v", candidates[0])
	}
	if _, err := os.Stat(store.ActivePath()); !os.IsNotExist(err) {
		t.Fatalf("status created active marker: %v", err)
	}

	out.Reset()
	stderr.Reset()
	if code := runSessionWithDependencies([]string{"begin"}, service, nil, nil, nil, nil, nil, &out, &stderr); code != 1 || !strings.Contains(stderr.String(), "recovery") {
		t.Fatalf("begin code=%d stderr=%q", code, stderr.String())
	}
	if _, err := store.Load(record.SessionID); err != nil {
		t.Fatalf("begin removed orphan record: %v", err)
	}
	if _, err := os.Stat(store.ActivePath()); !os.IsNotExist(err) {
		t.Fatalf("rejected begin created active marker: %v", err)
	}
}

func TestSessionRecoverRequiresExplicitOrphanIDAndKeepsUnselectedCandidates(t *testing.T) {
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"orphan-first", "orphan-second"} {
		record := session.Record{
			SessionID:          id,
			OriginalTheme:      "theme",
			OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/bg"},
			CreatedAt:          time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC),
		}
		if err := store.Save(record); err != nil {
			t.Fatal(err)
		}
	}
	service := session.NewService(store, cliOmarchy{})
	var out, stderr bytes.Buffer
	if code := runSessionWithDependencies([]string{"recover"}, service, nil, nil, nil, nil, nil, &out, &stderr); code != 1 || !strings.Contains(stderr.String(), "explicit session ID") {
		t.Fatalf("no-ID recover code=%d stderr=%q", code, stderr.String())
	}
	if _, err := store.Load("orphan-first"); err != nil {
		t.Fatalf("no-ID recovery changed first candidate: %v", err)
	}

	out.Reset()
	stderr.Reset()
	if code := runSessionWithDependencies([]string{"recover", "unknown"}, service, nil, nil, nil, nil, nil, &out, &stderr); code != 1 || !strings.Contains(stderr.String(), "not an orphan recovery candidate") {
		t.Fatalf("unknown-ID recover code=%d stderr=%q", code, stderr.String())
	}

	out.Reset()
	stderr.Reset()
	if code := runSessionWithDependencies([]string{"recover", "orphan-first"}, service, nil, nil, nil, nil, nil, &out, &stderr); code != 0 {
		t.Fatalf("selected recover code=%d stderr=%q", code, stderr.String())
	}
	var result session.RecoverResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.Recovered || result.SessionID != "orphan-first" {
		t.Fatalf("selected recovery result=%#v", result)
	}
	if _, err := store.Load("orphan-first"); err == nil {
		t.Fatal("selected orphan was not removed after success")
	}
	if _, err := store.Load("orphan-second"); err != nil {
		t.Fatalf("unselected orphan changed: %v", err)
	}
}

func TestSessionCancelRejectsOrphanBeforeDemoClose(t *testing.T) {
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	record := session.Record{
		SessionID:          "orphan-cancel",
		OriginalTheme:      "theme",
		OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/bg"},
		CreatedAt:          time.Now().UTC(),
	}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	demoStatePath := filepath.Join(store.SessionDir(record.SessionID), "demo-state.json")
	if err := os.WriteFile(demoStatePath, []byte("preserve-demo-state"), 0o600); err != nil {
		t.Fatal(err)
	}
	service := session.NewService(store, cliOmarchy{})
	demoService := demo.NewService(store)
	var out, stderr bytes.Buffer
	if code := runSessionWithDependencies([]string{"cancel", record.SessionID}, service, nil, nil, nil, demoService, nil, &out, &stderr); code != 1 || !strings.Contains(stderr.String(), "use session recover") {
		t.Fatalf("orphan cancel code=%d stderr=%q", code, stderr.String())
	}
	state, err := os.ReadFile(demoStatePath)
	if err != nil || string(state) != "preserve-demo-state" {
		t.Fatalf("Demo state changed before explicit recovery: data=%q err=%v", state, err)
	}
	if _, err := store.Load(record.SessionID); err != nil {
		t.Fatalf("orphan record changed on rejected Cancel: %v", err)
	}
}

func TestSessionBeginAcceptsInactiveStyleArgumentShape(t *testing.T) {
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	service := session.NewService(store, cliOmarchy{})
	var out, stderr bytes.Buffer
	args := []string{
		"begin", "--shell-style", "flat", "native",
		"--desktop-style", "invalid", "2", "native", "native", "native", "blur",
		"--bar-style", "native", "native", "semantic", "continuous",
	}
	if code := runSessionWithDependencies(args, service, nil, nil, nil, nil, nil, &out, &stderr); code != 1 || strings.Contains(stderr.String(), "usage:") {
		t.Fatalf("inactive-style argument shape was rejected before validation: code=%d stderr=%q", code, stderr.String())
	}
}

func TestSessionBeginAcceptsWindowOpacityAfterBarStyle(t *testing.T) {
	testenv.Isolate(t)
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	service := session.NewService(store, cliOmarchy{})
	var out, stderr bytes.Buffer
	args := []string{
		"begin", "--shell-style", "flat", "native", "native", "native",
		"--desktop-style", "solid", "-1", "default", "native", "native", "native", "native",
		"--bar-style", "native", "native", "semantic", "continuous", "native",
		"--window-opacity", "0",
	}
	if code := runSessionWithDependencies(args, service, nil, nil, nil, nil, nil, &out, &stderr); code != 0 {
		t.Fatalf("window opacity argument was rejected: code=%d stderr=%q", code, stderr.String())
	}
	active, _, err := store.LoadActive()
	if err != nil {
		t.Fatal(err)
	}
	record, err := store.Load(active.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if record.DesktopStyle.WindowOpacity == nil || *record.DesktopStyle.WindowOpacity != 0 {
		t.Fatalf("window opacity was not stored: %#v", record.DesktopStyle)
	}
	if err := service.Cancel(active.SessionID); err != nil {
		t.Fatal(err)
	}
}

func TestSessionResumeRecoversPendingApplyBeforeInspectingWorkspace(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	record := session.Record{
		SessionID:          "resume-apply",
		OriginalTheme:      "original",
		OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/background"},
		ApplyPhase:         session.ApplyPhaseCommitted,
		AppliedTheme:       "applied-theme",
		AppliedGeneration:  "generation-1",
		AppliedVariant:     "source",
		AppliedDisplayName: "Applied theme",
	}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveActive(session.ActiveRecord{SessionID: record.SessionID, CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	service := session.NewService(store, cliOmarchy{})
	applyService, err := apply.NewService(store, cliOmarchy{})
	if err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if code := runSessionWithDependencies([]string{"resume"}, service, nil, applyService, nil, nil, nil, &out, &stderr); code != 0 {
		t.Fatalf("resume code=%d stderr=%q", code, stderr.String())
	}
	var result struct {
		Active bool `json:"active"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Active {
		t.Fatalf("resume returned an unresolved active session: %s", out.String())
	}
	if _, err := os.Stat(store.SessionDir(record.SessionID)); !os.IsNotExist(err) {
		t.Fatalf("pending apply session still exists, err=%v", err)
	}
}

func TestSessionResumeRemainsRecoverableWhenGenerationArtifactsAreMissing(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	store, err := session.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	record := session.Record{
		SessionID:          "broken-generation",
		OriginalTheme:      "original",
		OriginalBackground: session.BackgroundRef{Kind: "external", Path: "/tmp/background"},
		GenerationID:       "missing-generation",
	}
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveActive(session.ActiveRecord{SessionID: record.SessionID, CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	settingsStore, err := settings.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	generationService := generation.NewService(store, settingsStore)
	service := session.NewService(store, cliOmarchy{})
	var out, stderr bytes.Buffer
	if code := runSessionWithDependencies([]string{"resume"}, service, nil, nil, nil, nil, generationService, &out, &stderr); code != 0 {
		t.Fatalf("resume code=%d stderr=%q", code, stderr.String())
	}
	var result resumeResponse
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.Active || result.WorkspaceResumable {
		t.Fatalf("resume=%#v, want active but not workspace resumable", result)
	}
}
