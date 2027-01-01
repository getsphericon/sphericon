package onsiteforms

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/onsiteformsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type Observation struct {
	ID, Version   int64
	ClientEventID string
	VisitorID     string
	Kind          onsiteformdef.ObservationKind
	Step          onsiteformdef.Step
	Device        onsiteformdef.FigureDevice
	Context       ResponseContext
	// SentAt and OccurredAt are the client's clock: visitors.Happened reads the age off them.
	SentAt, OccurredAt time.Time
}

func (in Observation) check() error {
	if err := visitors.CheckClientEventID(in.ClientEventID); err != nil {
		return err
	}
	if err := validation.Length(fieldname.Step, string(in.Step), onsiteformsbounds.FormStepIDMinLength, onsiteformsbounds.FormStepIDMaxLength); err != nil {
		return err
	}
	// A form is shown and closed on its start step; it is clicked and reached on any step it holds.
	held := in.Step == onsiteformdef.StepCapture || in.Step == onsiteformdef.StepSuccess
	anyStep := in.Kind == onsiteformdef.ObservationClicked || in.Kind == onsiteformdef.ObservationReached
	if !held || (in.Step != onsiteformdef.StepCapture && !anyStep) {
		return validation.RefuseField(fieldname.Step, "onsiteforms: invalid observation step", i18n.ErrorsOnsiteFormObservationStepInvalid)
	}
	return nil
}

// systemEvent is the System event an observation publishes and the daily figure it adds to. A
// reached step has neither: it is counted by step alone (ADR 0360).
func (in Observation) systemEvent() (string, Figures, error) {
	switch in.Kind {
	case onsiteformdef.ObservationShown:
		return systemevent.OnsiteFormShown, Figures{Views: 1}, nil
	case onsiteformdef.ObservationClosed:
		return systemevent.OnsiteFormClosed, Figures{Closes: 1}, nil
	case onsiteformdef.ObservationClicked:
		return systemevent.OnsiteFormClicked, Figures{Clicks: 1}, nil
	case onsiteformdef.ObservationReached:
		return "", Figures{}, nil
	default:
		return "", Figures{}, validation.RefuseField(fieldname.Kind, "onsiteforms: invalid observation kind", i18n.ErrorsOnsiteFormObservationKindInvalid)
	}
}

// Observe records the Tracker's interaction and its report increment in the same transaction, without
// the Workspace lock.
func (m *Submissions) Observe(ctx context.Context, s *scoped.Scoped, in Observation) error {
	if err := in.check(); err != nil {
		return err
	}
	action, figures, err := in.systemEvent()
	if err != nil {
		return err
	}
	visitorID, err := visitors.VisitorID(in.VisitorID)
	if err != nil {
		return err
	}
	// An observation takes no Workspace lock (ADR 0326): it reads the published version and the archive
	// state in its own transaction and adds to the day's figures with the atomic upsert, so a busy site
	// neither waits on a Publish, a Segment save or an order intake nor makes them wait. A Publish that
	// lands between the read and the commit leaves the observation in the version the visitor saw.
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		receipt := m.now()
		// Observations describe the content already on screen. Only submission has a completion deadline.
		form, version, err := publishedVersion(ctx, ts, in.ID, in.Version, onsiteformversion.FieldVersion, onsiteformversion.FieldPublishedAt)
		if err != nil {
			return err
		}
		if form.ArchivedAt != nil {
			return ErrNotFound
		}
		// The age picks the day of a rollup that is never pruned, and nobody saw a version before its
		// publication.
		at := visitors.Happened(receipt, in.SentAt, in.OccurredAt)
		if at.Before(*version.PublishedAt) {
			at = *version.PublishedAt
		}
		bucket := figureBucket{form: form.ID, version: version.ID, device: in.Device}
		if in.Kind == onsiteformdef.ObservationReached {
			// The receipt counts a repeated clientEventId once; no Event is published to do it.
			first, err := m.bus.ClaimReceiptIn(ctx, ts, "onsite_form.step_reached", in.ClientEventID)
			if err != nil || !first {
				return err
			}
			return bucket.reachedIn(ctx, ts, at, in.Step)
		}
		ev := &orchestrationevents.OnsiteFormObserved{
			Action:      action,
			WorkspaceID: s.WorkspaceID(),
			DedupID:     events.DedupKey("onsite_form_observation", s.WorkspaceID(), in.ClientEventID),
			OccurredAt:  at,
			VisitorID:   visitorID,
			Properties:  formProperties(form, version, in.Step, in.Device),
		}
		if err := in.Context.addTo(ev.Properties); err != nil {
			return err
		}
		return m.bus.ReserveAndPublishIn(ctx, ts, ev, func(ctx context.Context, available bool) (bool, error) {
			if !available {
				return false, nil
			}
			who, err := m.visitors.SeeIn(ctx, ts, visitors.Ref{VisitorID: visitorID})
			if err != nil {
				return false, err
			}
			ev.ContactID = who.ContactID
			err = bucket.recordIn(ctx, ts, at, figures)
			return err == nil, err
		})
	})
}
