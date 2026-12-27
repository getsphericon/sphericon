// Package senderreading reads what a Provider answers about one sender checked with its own
// settings (ADR 0403): access is the account's, and the sending feature is the sender's.
package senderreading

import "github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"

// Answer is the Provider's answer about one sender.
type Answer struct {
	Access accountcheck.CheckState
	Issue  accountcheck.CheckIssue
	// Feature is what was said of the sender's sending, nil when nothing was.
	Feature *Feature
	// PerDay is the account's quota of recipients a day, 0 for none.
	PerDay int64
}

// Feature is what an Answer says of the sender's sending.
type Feature struct {
	Availability accountcheck.CheckState
	Issue        accountcheck.CheckIssue
	// Quota says the sender's quota was read; PerSecond is its messages a second, 0 for none.
	Quota     bool
	PerSecond int64
}

// Reading is what an Answer means to the app.
type Reading struct {
	Availability accountcheck.CheckState
	Issue        accountcheck.CheckIssue
	// Answered says the Provider answered for the account, whatever it said of the sender.
	Answered bool
	// AccountRefused is a refusal of the app's token or its permissions, the Connection's.
	AccountRefused bool
	// SenderRefused is a refusal of this sender alone: a locked number or account of it, its
	// payment, or a number not connected.
	SenderRefused bool
	// Limits says the sender's limits were read; a nil one is a window the Provider does not bound.
	Limits            bool
	PerSecond, PerDay *int
}

// Read reads the answer.
func Read(a Answer) Reading {
	reading := Reading{Availability: accountcheck.CheckUnknown, Issue: a.Issue}
	switch a.Access {
	case accountcheck.CheckUnavailable:
		reading.Availability, reading.Answered = accountcheck.CheckUnavailable, true
		reading.AccountRefused = refused(a.Issue)
		return reading
	case accountcheck.CheckAvailable:
		reading.Answered = true
	case accountcheck.CheckUnknown:
		return reading
	}
	feature := a.Feature
	if feature == nil {
		return reading
	}
	reading.Issue = feature.Issue
	switch feature.Availability {
	case accountcheck.CheckAvailable:
		reading.Availability = accountcheck.CheckAvailable
	case accountcheck.CheckUnavailable:
		reading.Availability = accountcheck.CheckUnavailable
		reading.SenderRefused = refused(feature.Issue) || feature.Issue == accountcheck.IssueSetupRequired
	case accountcheck.CheckUnknown:
	}
	if feature.Quota {
		reading.Limits = true
		reading.PerSecond = limitOf(feature.PerSecond)
		// An account with no 24-hour limit reports no quota of its own.
		reading.PerDay = limitOf(a.PerDay)
	}
	return reading
}

func refused(issue accountcheck.CheckIssue) bool {
	return issue == accountcheck.IssueInvalidCredentials || issue == accountcheck.IssuePermissionDenied
}

// limitOf is a reported limit as it is stored; nil for none (0), and for one the app cannot hold to.
func limitOf(reported int64) *int {
	if reported <= 0 {
		return nil
	}
	return new(int(reported))
}
