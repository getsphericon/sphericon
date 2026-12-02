// Package approval is how a Publish of a Versioned definition of orchestration (a Rule, an
// Automation) approves what it makes live (ADR 0132): who wrote the draft, and the hosts the version
// reaches against the live one.
package approval

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/content/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// Authors is the store of one kind's Authors (ADR 0132): the generated author wrapper of the scope.
type Authors interface {
	// Unapproved reads the authors of the object id no approval stamped yet, earliest first.
	Unapproved(ctx context.Context, id int64) ([]ent.AuthorRecord, error)
	// Approve stamps the unapproved authors of the object id approved at at.
	Approve(ctx context.Context, id int64, at time.Time) error
	// Disown deletes the unapproved authors of the object id.
	Disown(ctx context.Context, id int64) error
}

// Approval is the approval of one kind of object O with versions V.
type Approval[O, V any] struct {
	authors func(s *ent.Scoped) Authors
	hostsOf func(live, version *V) ([]contenthosts.Host, error)
	hosts   *knownhosts.Module
	now     func() time.Time
}

// New is the Approval of a kind: authors is its author store in a scope; hostsOf is every host
// version reaches, and every called host it adds to live (nil before the first Publish), as its
// review lists them; hosts reviews and confirms them; now is the clock of the approval stamp.
func New[O, V any](authors func(s *ent.Scoped) Authors, hostsOf func(live, version *V) ([]contenthosts.Host, error), hosts *knownhosts.Module, now func() time.Time) *Approval[O, V] {
	return &Approval[O, V]{authors: authors, hostsOf: hostsOf, hosts: hosts, now: now}
}

// Review is what a Publish of an object would approve (ADR 0132): every author of a change to its
// draft since it was last published, earliest first, the hosts its draft reaches, and the revision
// that was read on. It warns and never blocks: Publish does not need it read.
type Review struct {
	Revision int64
	Authors  []ent.AuthorRecord
	// Hosts are the hosts a Publish would confirm, each marked new unless the Workspace knows it.
	Hosts []knownhosts.Reviewed
}

// Review reads the review of row's draft (versioneddefinition.Base: its live version when it has
// none, which has no unapproved author). row is read before its authors, so a write that commits in
// between can only add an author the revision does not hold yet, never hide one it does.
func (a *Approval[O, V]) Review(ctx context.Context, s *ent.Scoped, row versioneddefinition.Owner[O, V]) (Review, error) {
	st := row.VersionState()
	authors, err := a.authors(s).Unapproved(ctx, st.ID)
	if err != nil {
		return Review{}, err
	}
	found, err := a.hostsOf(st.Live, versioneddefinition.Base(row))
	if err != nil {
		return Review{}, err
	}
	hosts, err := a.hosts.Review(ctx, s, found)
	if err != nil {
		return Review{}, err
	}
	return Review{Revision: st.Revision, Authors: authors, Hosts: hosts}, nil
}

// Approve is versioneddefinition.Definition.Approve: it confirms the hosts version reaches against
// st.Live, which makes them known when a User in the app publishes, and stamps the object's
// unapproved authors approved, in the transaction of the Publish that approves them. An object
// nobody wrote since its last Publish has no row to stamp, which is no lost race: the latch holds
// for every row the approval sees.
func (a *Approval[O, V]) Approve(ctx context.Context, ts *ent.Scoped, st ent.VersionState[O, V], version *V) error {
	hosts, err := a.hostsOf(st.Live, version)
	if err != nil {
		return err
	}
	if err := a.hosts.Confirm(ctx, ts, hosts); err != nil {
		return err
	}
	at := a.now()
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		return true, a.authors(ts).Approve(ctx, st.ID, at)
	})
}

// Disown is versioneddefinition.Definition.Disown: it deletes the object's unapproved authors in the
// transaction of the Revert that drops its draft. The live version is again the latest, and nobody
// wrote it since it was approved.
func (a *Approval[O, V]) Disown(ctx context.Context, ts *ent.Scoped, id int64) error {
	return a.authors(ts).Disown(ctx, id)
}
