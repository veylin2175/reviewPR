package storage

import (
	"errors"
)

var (
	ErrTeamNotFound = errors.New("team not found")
	ErrUserNotFound = errors.New("user not found")

	ErrTeamExists = errors.New("team with this name already exists")
	ErrPRExists   = errors.New("pull request with this ID already exists")

	ErrPRNotFound  = errors.New("pull request not found")
	ErrPRMerged    = errors.New("cannot perform operation on merged PR")
	ErrNotAssigned = errors.New("user is not assigned to this PR as reviewer")
	ErrNoCandidate = errors.New("no active replacement candidate in team")
)
