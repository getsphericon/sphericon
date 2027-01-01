package automations

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/maypok86/otter/v2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

const (
	// maxTreesWeight is how much the decoded trees kept may weigh together (treeWeight).
	maxTreesWeight = 32 << 20
	// maxTreeSize is the largest tree kept, by its encoded size: a larger one is read and decoded
	// on every step rather than push out the trees of many ordinary versions.
	maxTreeSize = 2 << 20
	// treeOverhead is what an entry weighs besides its encoded steps, so that many small versions
	// are bounded too.
	treeOverhead = 512
)

// treeKey is a version as its steps were last written: its id and when its row was last written,
// in microseconds, the precision Postgres keeps. Every write of a version's steps moves updated_at
// (ent's update default): an edit of a draft and the Secret re-encryption sweep's rewrite of the
// sealed fields of its HTTP steps (SecretSweeps) alike, so a rewritten version is another key.
type treeKey struct {
	id      int64
	updated int64
}

// versionTree is a version's tree, decoded and indexed, and the size of its encoded steps.
type versionTree struct {
	index *automationstep.Index
	size  int
}

func treeWeight(_ treeKey, t versionTree) uint32 {
	return narrow.Uint32(min(t.size, maxTreeSize) + treeOverhead)
}

// versionTrees are the trees of the versions that Enrollments step through, decoded once per
// write of a version rather than on every step of every Enrollment: a step reads only the
// version's id, its updated_at and its Enrollment key, and the steps when its tree is not kept.
//
// A tree is shared by the steps that run concurrently on its version, so it is only read: the
// Steps the Index hands out are the tree's own. The step path reads them and writes into none:
// httpcall.Open builds the opened call apart from the stored one, Outbound send copies a Telegram
// step's buttons into its own message, and the Conditions of a Branch or a Wait for event are only
// read. TestAKeptTreeServesConcurrentSteps runs concurrent HTTP steps on one tree under the race
// detector. The Event paths (wake, a Wait for message, endOnEvent) still read their versions with
// the Enrollments.
type versionTrees struct {
	cache *otter.Cache[treeKey, versionTree]
}

func newVersionTrees() *versionTrees {
	return &versionTrees{cache: otter.Must(&otter.Options[treeKey, versionTree]{
		MaximumWeight: maxTreesWeight,
		Weigher:       treeWeight,
	})}
}

// runVersion is what a step reads of the version its Enrollment began on: the version's id and
// number, its Enrollment key and its tree.
type runVersion struct {
	id            int64
	number        int
	enrollmentKey *string
	index         *automationstep.Index
}

// loadByID reads the version id for a step: its tree from the kept ones when the version was not
// written since, else read with the steps, decoded and kept under the updated_at of the same read,
// so a rewrite that lands between the two reads is read again by the next step.
func (t *versionTrees) loadByID(ctx context.Context, s *scoped.Scoped, id int64) (runVersion, error) {
	head, err := s.AutomationVersion().Query().
		Where(automationversion.ID(id)).
		Select(versionHead...).
		Only(ctx)
	if err != nil {
		return runVersion{}, err
	}
	return t.loadFromHead(ctx, s, head)
}

// versionHead is the columns loadFromHead reads of a version, besides its id.
var versionHead = []string{automationversion.FieldVersion, automationversion.FieldUpdatedAt, automationversion.FieldEnrollmentKey}

// loadFromHead loads a version whose head (versionHead) is read already, as an eager load of the runs
// standing on it reads it.
func (t *versionTrees) loadFromHead(ctx context.Context, s *scoped.Scoped, head *ent.AutomationVersion) (runVersion, error) {
	id := head.ID
	if tree, ok := t.cache.GetIfPresent(treeKey{id: id, updated: head.UpdatedAt.UnixMicro()}); ok {
		return runVersion{id: id, number: head.Version, enrollmentKey: head.EnrollmentKey, index: tree.index}, nil
	}
	v, err := s.AutomationVersion().Query().
		Where(automationversion.ID(id)).
		Select(automationversion.FieldSteps, automationversion.FieldVersion, automationversion.FieldUpdatedAt, automationversion.FieldEnrollmentKey).
		Only(ctx)
	if err != nil {
		return runVersion{}, err
	}
	index := automationstep.NewIndex(v.Steps)
	encoded, err := json.Marshal(v.Steps)
	if err != nil {
		return runVersion{}, fmt.Errorf("weigh the steps of version %d: %w", id, err)
	}
	if len(encoded) <= maxTreeSize {
		t.cache.Set(treeKey{id: id, updated: v.UpdatedAt.UnixMicro()}, versionTree{index: index, size: len(encoded)})
	}
	return runVersion{id: id, number: v.Version, enrollmentKey: v.EnrollmentKey, index: index}, nil
}
