package models

import (
	"crypto/sha256"
	"fmt"
	"os"
)

// RawIndexState identifies the exact contents and metadata of a Git index.
type RawIndexState struct {
	Exists bool
	Mode   os.FileMode
	Digest [sha256.Size]byte
}

// HeadSnapshot identifies the symbolic reference and object at HEAD.
type HeadSnapshot struct {
	Name string
	Hash string
}

// StagingSessionPhase describes the lifecycle of a staging session.
type StagingSessionPhase uint8

const (
	StagingSessionPrepared StagingSessionPhase = iota
	StagingSessionNoChanges
	StagingSessionCommitting
	StagingSessionCommitted
	StagingSessionFailed
	StagingSessionRecoveryRequired
	StagingSessionFinished
)

// StagingSessionState owns a private index for one commit invocation.
type StagingSessionState struct {
	Files             []string
	IndexPath         string
	PrivateIndexPath  string
	IndexMode         os.FileMode
	IndexState        []byte
	RawIndexState     RawIndexState
	PrivateIndexState []byte
	BaseTree          string
	ExpectedHead      HeadSnapshot
	MergeHeads        []string
	UsingExisting     bool
	Phase             StagingSessionPhase
	Closed            bool
	LeaseHeld         bool
	Recovery          *CommitRecoveryError
}

// UsesExistingStaging reports whether the session started from an already
// staged index rather than staging working-tree changes itself.
func (s *StagingSessionState) UsesExistingStaging() bool {
	return s != nil && s.UsingExisting
}

// IsMerge reports whether the session concludes an in-progress merge.
func (s *StagingSessionState) IsMerge() bool {
	return s != nil && len(s.MergeHeads) != 0
}

// IsInitial reports whether the session creates the first commit of an unborn
// branch. A captured HEAD always has a name; an unborn one has no commit hash.
func (s *StagingSessionState) IsInitial() bool {
	return s != nil && s.ExpectedHead.Name != "" && s.ExpectedHead.Hash == ""
}

// CommitResult identifies the commit created by native Git and records its
// final message after commit-msg hooks have run.
type CommitResult struct {
	Hash    string
	Message string
}

// PushResult identifies where the current branch was pushed and the review
// URL for it, when one could be determined.
type PushResult struct {
	Remote          string
	Branch          string
	MergeRequestURL string
}

// CommitRecoveryError means automatic rollback or index promotion would risk
// losing repository state. The retained paths are available for inspection
// and manual recovery.
type CommitRecoveryError struct {
	StandardIndexLockPath string
	PrivateIndexPath      string
	ExpectedHEAD          string
	CurrentHEAD           string
	Action                string
	Cause                 error
}

func (e *CommitRecoveryError) Error() string {
	return fmt.Sprintf(
		"commit outcome requires recovery: %s (index lock: %s; private index: %s): %v",
		e.Action,
		e.StandardIndexLockPath,
		e.PrivateIndexPath,
		e.Cause,
	)
}

func (e *CommitRecoveryError) Unwrap() error {
	return e.Cause
}
