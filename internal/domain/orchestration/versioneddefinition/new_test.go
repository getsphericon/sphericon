package versioneddefinition_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
)

// Every refusal of a kind is its own: a lifecycle built without one would answer a move with no
// refusal, or a bare error the server turns into a 500, so New refuses to build it.
func TestNewRefusesAKindThatNamesNotEveryRefusal(t *testing.T) {
	refusal := errors.New("refused")
	every := versioneddefinition.Errors{NotFound: refusal, Archived: refusal, NothingToPublish: refusal, NothingToRevert: refusal, RevisionChanged: refusal}
	approval := versioneddefinition.NewApproval[ent.Automation, ent.AutomationVersion](nil, nil, nil, time.Now)
	for _, missing := range []struct {
		name  string
		clear func(*versioneddefinition.Errors)
	}{
		{"NotFound", func(e *versioneddefinition.Errors) { e.NotFound = nil }},
		{"Archived", func(e *versioneddefinition.Errors) { e.Archived = nil }},
		{"NothingToPublish", func(e *versioneddefinition.Errors) { e.NothingToPublish = nil }},
		{"NothingToRevert", func(e *versioneddefinition.Errors) { e.NothingToRevert = nil }},
		{"RevisionChanged", func(e *versioneddefinition.Errors) { e.RevisionChanged = nil }},
	} {
		t.Run(missing.name, func(t *testing.T) {
			errs := every
			missing.clear(&errs)
			assert.Panics(t, func() {
				versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, nil, approval, errs, time.Now)
			})
		})
	}
	assert.NotPanics(t, func() {
		versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, nil, approval, every, time.Now)
	})
}

// Every kind approves what its Publish makes live (ADR 0132, ADR 0207): a lifecycle built without
// an Approval would fail its first Publish, so New refuses to build it.
func TestNewRefusesAKindWithoutAnApproval(t *testing.T) {
	refusal := errors.New("refused")
	every := versioneddefinition.Errors{NotFound: refusal, Archived: refusal, NothingToPublish: refusal, NothingToRevert: refusal, RevisionChanged: refusal}
	assert.Panics(t, func() {
		versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, nil, nil, every, time.Now)
	})
}
