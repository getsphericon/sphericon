package onsiteforms

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteformdailyfigures"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type Observation struct {
	ID, Version   int64
	ClientEventID string
	VisitorID     string
	Action        string
	Step          string
	Device        onsiteformdailyfigures.Device
	Context       ResponseContext
}

// Observe records the Tracker's interaction and its report increment in the same transaction.
func (m *Submissions) Observe(ctx context.Context, s *ent.Scoped, in Observation) error {
	visitorID, err := visitors.VisitorID(in.VisitorID)
	if err != nil {
		return err
	}
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		now := m.now()
		form, version, err := submissionVersion(ctx, l.Scope(), in.ID, in.Version, now)
		if errors.Is(err, ErrSubmissionClosed) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		ev := &orchestrationevents.OnsiteFormObserved{
			Action:      in.Action,
			WorkspaceID: s.WorkspaceID(),
			DedupID:     events.DedupKey("onsite_form_observation", s.WorkspaceID(), in.ClientEventID),
			OccurredAt:  now,
			VisitorID:   visitorID,
			Properties: map[string]any{
				"formId": convert.ID[string](form.ID), "formName": form.Name,
				"versionId": convert.ID[string](version.ID), "version": version.Version,
				"step": in.Step, "device": string(in.Device),
			},
		}
		if err := in.Context.addTo(ev.Properties); err != nil {
			return err
		}
		return m.bus.ReserveAndPublishIn(ctx, l.Scope(), ev, func(ctx context.Context, available bool) (bool, error) {
			if !available {
				return false, nil
			}
			who, err := m.visitors.SeeIn(ctx, l.Scope(), visitors.Ref{VisitorID: visitorID})
			if err != nil {
				return false, err
			}
			ev.ContactID = who.ContactID
			var figures Figures
			switch in.Action {
			case systemevent.OnsiteFormShown:
				figures.Views = 1
			case systemevent.OnsiteFormClosed:
				figures.Closes = 1
			case systemevent.OnsiteFormClicked:
				figures.Clicks = 1
			}
			err = recordFiguresIn(ctx, l.Scope(), form.ID, version.ID, in.Device, now, figures)
			return err == nil, err
		})
	})
}
