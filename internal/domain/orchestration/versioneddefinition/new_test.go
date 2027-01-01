package versioneddefinition_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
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
				versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, archiving{}, approval, errs, time.Now)
			})
		})
	}
	assert.NotPanics(t, func() {
		versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, archiving{}, approval, every, time.Now)
	})
}

// Every kind approves what its Publish makes live (ADR 0132, ADR 0207): a lifecycle built without
// an Approval would fail its first Publish, so New refuses to build it.
func TestNewRefusesAKindWithoutAnApproval(t *testing.T) {
	refusal := errors.New("refused")
	every := versioneddefinition.Errors{NotFound: refusal, Archived: refusal, NothingToPublish: refusal, NothingToRevert: refusal, RevisionChanged: refusal}
	assert.Panics(t, func() {
		versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, archiving{}, nil, every, time.Now)
	})
}

// plain is a kind that is discarded: it leaves Archivable out. Its methods are never called.
type plain struct {
	versioneddefinition.Definition[ent.Automation, ent.AutomationVersion, any, any]
}

// archiving is a kind that is archived.
type archiving struct{ plain }

func (archiving) Archivable(context.Context, *scoped.WorkspaceLocked, *ent.Automation) error {
	return nil
}

// A kind is archived or discarded, never both (ADR 0100): the lifecycle refuses the other moves
// before it reads the object, so a kind that leaves Archivable out is never archived unchecked.
func TestALifecycleArchivesOnlyAnArchivingKind(t *testing.T) {
	refusal := errors.New("refused")
	errs := versioneddefinition.Errors{NotFound: refusal, Archived: refusal, NothingToPublish: refusal, NothingToRevert: refusal, RevisionChanged: refusal}
	approval := versioneddefinition.NewApproval[ent.Automation, ent.AutomationVersion](nil, nil, nil, time.Now)
	discarded := versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, plain{}, approval, errs, time.Now)
	archived := versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, archiving{}, approval, errs, time.Now)

	_, err := discarded.Archive(t.Context(), nil, 1)
	require.ErrorIs(t, err, scoped.ErrNotArchivable)
	_, err = discarded.Unarchive(t.Context(), nil, 1)
	require.ErrorIs(t, err, scoped.ErrNotArchivable)
	require.ErrorIs(t, archived.Discard(t.Context(), nil, 1), scoped.ErrNotDiscardable)
}

// A kind that is never archived names no Archived refusal: New takes NotFound for it.
func TestNewTakesNoArchivedRefusalOfADiscardedKind(t *testing.T) {
	refusal := errors.New("refused")
	errs := versioneddefinition.Errors{NotFound: refusal, NothingToPublish: refusal, NothingToRevert: refusal, RevisionChanged: refusal}
	approval := versioneddefinition.NewApproval[ent.Automation, ent.AutomationVersion](nil, nil, nil, time.Now)
	assert.NotPanics(t, func() {
		versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, plain{}, approval, errs, time.Now)
	})
	assert.Panics(t, func() {
		versioneddefinition.New[ent.Automation, ent.AutomationVersion, any, any](nil, archiving{}, approval, errs, time.Now)
	})
}
