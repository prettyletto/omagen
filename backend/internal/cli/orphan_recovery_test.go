package cli

import (
	"errors"
	"reflect"
	"testing"

	"github.com/prettyletto/omagen/backend/internal/session"
)

func TestRunOrphanRecoveryCallsOwnersInOrderAndReturnsSelectedSession(t *testing.T) {
	lockPath := t.TempDir() + "/session.lock"
	events := []string{}
	selected := session.OrphanCandidate{SessionID: "candidate-selected"}
	other := session.OrphanCandidate{SessionID: "candidate-other"}
	result, err := runOrphanRecovery(
		selected.SessionID,
		lockPath,
		func() ([]session.OrphanCandidate, error) {
			events = append(events, "list")
			return []session.OrphanCandidate{other, selected}, nil
		},
		func(id string) error {
			events = append(events, "demo:"+id)
			return nil
		},
		func(id string) (bool, error) {
			events = append(events, "apply:"+id)
			return true, nil
		},
		func(id string) (session.RecoverResult, error) {
			events = append(events, "session:"+id)
			return session.RecoverResult{Recovered: true, SessionID: id}, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"list", "demo:candidate-selected", "apply:candidate-selected", "session:candidate-selected"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("owner order=%v, want %v", events, want)
	}
	if !result.Recovered || result.SessionID != selected.SessionID {
		t.Fatalf("recovery result=%#v", result)
	}
}

func TestRunOrphanRecoveryRejectsMissingAndUnknownIDsBeforeOwners(t *testing.T) {
	for _, sessionID := range []string{"", "not-a-candidate"} {
		t.Run(sessionID, func(t *testing.T) {
			events := []string{}
			_, err := runOrphanRecovery(
				sessionID,
				t.TempDir()+"/session.lock",
				func() ([]session.OrphanCandidate, error) {
					events = append(events, "list")
					return []session.OrphanCandidate{{SessionID: "candidate"}}, nil
				},
				func(string) error { events = append(events, "demo"); return nil },
				func(string) (bool, error) { events = append(events, "apply"); return false, nil },
				func(string) (session.RecoverResult, error) {
					events = append(events, "session")
					return session.RecoverResult{}, nil
				},
			)
			if err == nil {
				t.Fatal("invalid selection unexpectedly recovered")
			}
			if !reflect.DeepEqual(events, []string{"list"}) {
				t.Fatalf("owners ran before candidate validation: %v", events)
			}
		})
	}
}

func TestRunOrphanRecoveryStopsAtTheFirstFailedOwner(t *testing.T) {
	for _, failedOwner := range []string{"demo", "apply", "session"} {
		t.Run(failedOwner, func(t *testing.T) {
			events := []string{}
			fail := errors.New("injected " + failedOwner + " failure")
			_, err := runOrphanRecovery(
				"candidate",
				t.TempDir()+"/session.lock",
				func() ([]session.OrphanCandidate, error) {
					events = append(events, "list")
					return []session.OrphanCandidate{{SessionID: "candidate"}}, nil
				},
				func(string) error {
					events = append(events, "demo")
					if failedOwner == "demo" {
						return fail
					}
					return nil
				},
				func(string) (bool, error) {
					events = append(events, "apply")
					if failedOwner == "apply" {
						return false, fail
					}
					return false, nil
				},
				func(string) (session.RecoverResult, error) {
					events = append(events, "session")
					if failedOwner == "session" {
						return session.RecoverResult{}, fail
					}
					return session.RecoverResult{Recovered: true, SessionID: "candidate"}, nil
				},
			)
			if !errors.Is(err, fail) {
				t.Fatalf("error=%v, want %v", err, fail)
			}
			want := []string{"list", "demo"}
			if failedOwner != "demo" {
				want = append(want, "apply")
			}
			if failedOwner == "session" {
				want = append(want, "session")
			}
			if !reflect.DeepEqual(events, want) {
				t.Fatalf("events=%v, want %v", events, want)
			}
		})
	}
}
