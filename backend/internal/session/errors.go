package session

import "errors"

var (
	ErrActiveSession          = errors.New("another Omagen session is already active")
	ErrSessionNotActive       = errors.New("session is not the active Omagen session")
	ErrActiveSessionCorrupt   = errors.New("active Omagen session cannot be recovered safely")
	ErrOrphanRecoveryRequired = errors.New("orphan session recovery is required before starting or cancelling a session")
	ErrOrphanSessionNotFound  = errors.New("selected session is not an orphan recovery candidate")
	ErrApplyInProgress        = errors.New("an Apply transaction is already in progress")
)
