package cleanup

import "github.com/prettyletto/omagen/backend/internal/session"

type Result struct {
	OK                    bool                      `json:"ok"`
	ActiveSession         string                    `json:"active_session,omitempty"`
	RecoveryRequired      bool                      `json:"recovery_required,omitempty"`
	OrphanCandidates      []session.OrphanCandidate `json:"orphan_candidates,omitempty"`
	PreviewAliasesRemoved int                       `json:"preview_aliases_removed"`
	TempDirsRemoved       int                       `json:"temp_dirs_removed"`
	DemoDirsRemoved       int                       `json:"demo_dirs_removed"`
	SessionDirsRemoved    int                       `json:"session_dirs_removed"`
	Warnings              []string                  `json:"warnings,omitempty"`
}
