package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/prettyletto/omagen/backend/internal/fsutil"
)

type Store struct {
	root       string
	legacyRoot string
	removeAll  func(string) error
}

func NewStore() (*Store, error) {
	stateRoot, err := fsutil.UserStateDir("omagen")
	if err != nil {
		return nil, err
	}
	legacyRoot := ""
	if cacheRoot, cacheErr := os.UserCacheDir(); cacheErr == nil {
		legacyRoot = filepath.Join(cacheRoot, "omagen", "sessions")
	}
	return &Store{root: filepath.Join(stateRoot, "sessions"), legacyRoot: legacyRoot}, nil
}

func (s *Store) Save(record Record) error {
	return s.saveInSessionDir(record, s.primarySessionDir(record.SessionID))
}

func (s *Store) saveInSessionDir(record Record, sessionDir string) error {
	if err := validateRecord(record, record.SessionID); err != nil {
		return err
	}
	primaryDir := filepath.Clean(s.primarySessionDir(record.SessionID))
	legacyDir := ""
	if s.legacyRoot != "" {
		legacyDir = filepath.Clean(filepath.Join(s.legacyRoot, record.SessionID))
	}
	cleanSessionDir := filepath.Clean(sessionDir)
	if cleanSessionDir != primaryDir && cleanSessionDir != legacyDir {
		return fmt.Errorf("session directory is outside configured store roots")
	}
	if err := fsutil.AtomicWriteJSON(filepath.Join(cleanSessionDir, "session.json"), record, 0o600); err != nil {
		return fmt.Errorf("persist session record: %w", err)
	}
	return nil
}

func (s *Store) Load(sessionID string) (Record, error) {
	if !validSessionID(sessionID) {
		return Record{}, fmt.Errorf("invalid session id")
	}

	data, err := fsutil.ReadFileLimited(filepath.Join(s.SessionDir(sessionID), "session.json"), fsutil.MaxStateFileBytes)
	if err != nil {
		return Record{}, fmt.Errorf("read session record: %w", err)
	}

	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return Record{}, fmt.Errorf("decode session record: %w", err)
	}
	if err := validateRecord(record, sessionID); err != nil {
		return Record{}, err
	}

	return record, nil
}

// ListOrphanCandidates returns every valid session record when no active
// marker exists. It is read-only and never chooses a candidate. Callers that
// mutate lifecycle state must hold MutationLockPath while using this result.
func (s *Store) ListOrphanCandidates() ([]OrphanCandidate, error) {
	_, active, err := s.LoadActive()
	if err != nil {
		return nil, err
	}
	if active {
		return nil, nil
	}

	roots := []string{s.root}
	if s.legacyRoot != "" && filepath.Clean(s.legacyRoot) != filepath.Clean(s.root) {
		roots = append(roots, s.legacyRoot)
	}
	scanned := make([]map[string]candidateEntry, len(roots))
	for index, root := range roots {
		entries, readErr := os.ReadDir(root)
		if os.IsNotExist(readErr) {
			scanned[index] = map[string]candidateEntry{}
			continue
		}
		if readErr != nil {
			return nil, fmt.Errorf("read session directory %s: %w", root, readErr)
		}
		candidates := make(map[string]candidateEntry, len(entries))
		for _, entry := range entries {
			id := entry.Name()
			if !validSessionID(id) {
				continue
			}
			candidate := candidateEntry{}
			if entry.IsDir() {
				record, valid, loadErr := loadRecordForCandidate(filepath.Join(root, id), id)
				if loadErr != nil {
					return nil, fmt.Errorf("inspect orphan session %s: %w", id, loadErr)
				}
				if valid {
					candidate.record = record
					candidate.valid = true
				}
			}
			candidates[id] = candidate
		}
		scanned[index] = candidates
	}

	if len(scanned) > 1 {
		for id, primary := range scanned[0] {
			legacy, duplicate := scanned[1][id]
			if duplicate && (primary.valid || legacy.valid) {
				return nil, fmt.Errorf("ambiguous orphan session %s exists in both primary and legacy session directories", id)
			}
		}
	}

	byID := make(map[string]OrphanCandidate)
	for _, candidates := range scanned {
		for id, entry := range candidates {
			if entry.valid {
				byID[id] = orphanCandidateFromRecord(entry.record)
			}
		}
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]OrphanCandidate, 0, len(ids))
	for _, id := range ids {
		result = append(result, byID[id])
	}
	return result, nil
}

type candidateEntry struct {
	valid  bool
	record Record
}

func loadRecordForCandidate(sessionDir, expectedID string) (Record, bool, error) {
	dirInfo, err := os.Lstat(sessionDir)
	if os.IsNotExist(err) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	if dirInfo.Mode()&os.ModeSymlink != 0 || !dirInfo.IsDir() {
		return Record{}, false, nil
	}
	recordPath := filepath.Join(sessionDir, "session.json")
	fileInfo, err := os.Lstat(recordPath)
	if os.IsNotExist(err) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	if fileInfo.Mode()&os.ModeSymlink != 0 || !fileInfo.Mode().IsRegular() {
		return Record{}, false, nil
	}
	data, err := fsutil.ReadFileLimited(recordPath, fsutil.MaxStateFileBytes)
	if err != nil {
		return Record{}, false, err
	}
	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return Record{}, false, nil
	}
	if err := validateRecord(record, expectedID); err != nil {
		return Record{}, false, nil
	}
	return record, true, nil
}

func orphanCandidateFromRecord(record Record) OrphanCandidate {
	workflow := record.Workflow
	if workflow == "" {
		workflow = "generate"
	}
	applyPhase := string(record.ApplyPhase)
	if applyPhase == "" {
		applyPhase = "none"
	}
	return OrphanCandidate{SessionID: record.SessionID, CreatedAt: record.CreatedAt, Workflow: workflow, ApplyPhase: applyPhase}
}

func (s *Store) Delete(sessionID string) error {
	if !validSessionID(sessionID) {
		return fmt.Errorf("invalid session id")
	}
	var errs []error
	if err := s.removeAllAndSync(s.primarySessionDir(sessionID)); err != nil {
		errs = append(errs, err)
	}
	if s.legacyRoot != "" {
		if err := s.removeAllAndSync(filepath.Join(s.legacyRoot, sessionID)); err != nil {
			errs = append(errs, err)
		}
	}
	// Preview/apply history was removed. Clean any protocol journal left by an
	// older engine when its owning session is cleared.
	if err := s.removeAllAndSync(filepath.Join(s.StateRoot(), "protocol", sessionID)); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func (s *Store) removeAllAndSync(path string) error {
	if s.removeAll != nil {
		return s.removeAll(path)
	}
	return fsutil.RemoveAllAndSync(path)
}

func (s *Store) SessionDir(sessionID string) string {
	primary := s.primarySessionDir(sessionID)
	if _, err := os.Stat(primary); err == nil {
		return primary
	}
	if s.legacyRoot != "" && validSessionID(sessionID) {
		legacy := filepath.Join(s.legacyRoot, sessionID)
		if _, err := os.Stat(legacy); err == nil {
			return legacy
		}
	}
	return primary
}

func (s *Store) Root() string { return s.root }

func (s *Store) primarySessionDir(sessionID string) string { return filepath.Join(s.root, sessionID) }

func validateRecord(record Record, expectedID string) error {
	if !validSessionID(record.SessionID) {
		return fmt.Errorf("session has invalid id")
	}
	if record.SessionID != expectedID {
		return fmt.Errorf("session id mismatch")
	}
	if record.OriginalTheme == "" {
		return fmt.Errorf("session has no original theme")
	}
	if record.OriginalBackground.Kind == "" {
		return fmt.Errorf("session has no original background kind")
	}
	if record.OriginalBackground.Path == "" {
		return fmt.Errorf("session has no original background path")
	}
	if record.Workflow == "" {
		record.Workflow = "generate"
	}
	if record.Workflow != "generate" && record.Workflow != "theme-edit" {
		return fmt.Errorf("session has unknown workflow %q", record.Workflow)
	}
	if record.Workflow == "theme-edit" {
		if record.ThemeEdit == nil || record.ThemeEdit.SourceID == "" || record.ThemeEdit.SourceName == "" || record.ThemeEdit.SourcePath == "" || record.ThemeEdit.SourceKind == "" {
			return fmt.Errorf("theme-edit session has incomplete source metadata")
		}
	} else if record.ThemeEdit != nil {
		return fmt.Errorf("generated session has theme-edit metadata")
	}
	switch record.ApplyPhase {
	case ApplyPhaseNone:
		if record.AppliedTheme != "" || record.AppliedGeneration != "" || record.AppliedVariant != "" || record.AppliedDisplayName != "" || record.AppliedBackup != "" {
			return fmt.Errorf("session has apply metadata without a transaction phase")
		}
	case ApplyPhasePrepared, ApplyPhaseCommitted:
		if !validSessionComponent(record.AppliedTheme) {
			return fmt.Errorf("session has invalid applied theme")
		}
		if !validSessionComponent(record.AppliedGeneration) {
			return fmt.Errorf("session has invalid applied generation")
		}
		if !validApplyVariant(record.AppliedVariant) {
			return fmt.Errorf("session has invalid applied variant")
		}
		if record.AppliedDisplayName == "" {
			return fmt.Errorf("session has no applied display name")
		}
		if record.AppliedBackup != "" && record.AppliedBackup != "replacement-backup" {
			return fmt.Errorf("session has invalid applied backup")
		}
	default:
		return fmt.Errorf("session has unknown apply phase %q", record.ApplyPhase)
	}
	return nil
}

func validSessionComponent(value string) bool {
	if value == "." || value == ".." || !validSessionID(value) {
		return false
	}
	for _, r := range value {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return false
		}
	}
	return true
}

func validApplyVariant(value string) bool {
	switch value {
	case "source", "calm", "mute", "deep", "vibrant", "balanced":
		return true
	default:
		return false
	}
}

func validSessionID(sessionID string) bool {
	return sessionID != "" && sessionID != "." && sessionID != ".." && filepath.Base(sessionID) == sessionID
}
