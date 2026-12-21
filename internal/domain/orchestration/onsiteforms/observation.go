package onsiteforms

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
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
}

func (in Observation) actionAndFigures() (string, Figures, error) {
	if err := visitors.CheckClientEventID(in.ClientEventID); err != nil {
		return "", Figures{}, err
	}
	if in.Step != onsiteformdef.StepCapture && (in.Step != onsiteformdef.StepSuccess || in.Kind != onsiteformdef.ObservationClicked) {
		return "", Figures{}, validation.RefuseField(fieldname.Step, "onsiteforms: invalid observation step", i18n.ErrorsOnsiteFormObservationStepInvalid)
	}
	switch in.Kind {
	case onsiteformdef.ObservationShown:
		return systemevent.OnsiteFormShown, Figures{Views: 1}, nil
	case onsiteformdef.ObservationClosed:
		return systemevent.OnsiteFormClosed, Figures{Closes: 1}, nil
	case onsiteformdef.ObservationClicked:
		return systemevent.OnsiteFormClicked, Figures{Clicks: 1}, nil
	default:
		return "", Figures{}, validation.RefuseField(fieldname.Kind, "onsiteforms: invalid observation kind", i18n.ErrorsOnsiteFormObservationKindInvalid)
	}
}

// Observe records the Tracker's interaction and its report increment in the same transaction, without
// the Workspace lock.
func (m *Submissions) Observe(ctx context.Context, s *ent.Scoped, in Observation) error {
	action, figures, err := in.actionAndFigures()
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
	return m.bus.WithinCollectionTx(ctx, s, func(ts *ent.Scoped) error {
		now := m.now()
		// Observations describe the content already on screen. Only submission has a completion deadline.
		form, version, err := publishedVersion(ctx, ts, in.ID, in.Version)
		if err != nil {
			return err
		}
		if form.ArchivedAt != nil {
			return ErrNotFound
		}
		ev := &orchestrationevents.OnsiteFormObserved{
			Action:      action,
			WorkspaceID: s.WorkspaceID(),
			DedupID:     events.DedupKey("onsite_form_observation", s.WorkspaceID(), in.ClientEventID),
			OccurredAt:  now,
			VisitorID:   visitorID,
			Properties: map[string]any{
				"formId": convert.ID[string](form.ID), "formName": form.Name,
				"versionId": convert.ID[string](version.ID), "version": version.Version,
				"step": string(in.Step), "device": string(in.Device),
			},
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
			err = (figureBucket{form: form.ID, version: version.ID, device: in.Device}).recordIn(ctx, ts, now, figures)
			return err == nil, err
		})
	})
}
