package onsiteforms

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

type PublicAudience string

const (
	PublicEveryone     PublicAudience = "everyone"
	PublicAnonymous    PublicAudience = "anonymous"
	PublicPersonalized PublicAudience = "personalized"
)

// PublicForm is the display information safe to share in the Workspace configuration.
type PublicForm struct {
	ID          string
	Version     string
	Format      onsiteformdef.Format
	PublishedAt time.Time
	Audience    PublicAudience
	Rules       onsiteformdef.Rules
	StartsAt    *time.Time
	EndsAt      *time.Time
	// RequireVerifiedAddress is the Workspace's switch: the success step shows its "check your inbox"
	// blocks while it is on (ADR 0428).
	RequireVerifiedAddress bool
}

// PublicContent identifies the version whose content the browser fetched.
type PublicContent struct {
	ID      string
	Version string
	Content onsiteformdef.Content
}

func (*Module) PublicList(ctx context.Context, s *scoped.Scoped) ([]PublicForm, error) {
	versions, err := liveVersions(s).
		Select(onsiteformversion.FieldOnsiteFormID, onsiteformversion.FieldPublishedAt, onsiteformversion.FieldAudience, onsiteformversion.FieldDisplayRules).
		WithOnsiteForm(func(q *ent.OnsiteFormQuery) { q.Select(onsiteform.FieldFormat) }).
		Order(onsiteformversion.ByOnsiteFormID()).All(ctx)
	if err != nil || len(versions) == 0 {
		return []PublicForm{}, err
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	forms := make([]PublicForm, 0, len(versions))
	var zone *time.Location
	for _, version := range versions {
		form := PublicForm{
			ID: convert.ID[string](version.OnsiteFormID), Version: convert.ID[string](version.ID),
			Format: version.Edges.OnsiteForm.Format, PublishedAt: *version.PublishedAt, Audience: publicAudience(version.Audience), Rules: version.DisplayRules,
			RequireVerifiedAddress: ws.RequireVerifiedAddress,
		}
		if schedule := form.Rules.Schedule; schedule != (onsiteformdef.Schedule{}) {
			if zone == nil {
				zone, err = timezone.Zone(nil, ws.Timezone)
				if err != nil {
					return nil, err
				}
			}
			start, end, err := formScheduleTimes(schedule, zone)
			if err != nil {
				// A Workspace zone change can invert a window with mixed absolute and local dates.
				// Keep its live version available for explicit viewing and its schedule closed.
				start, end = time.Time{}, time.Time{}
			}
			form.StartsAt, form.EndsAt = &start, &end
		}
		forms = append(forms, form)
	}
	return forms, nil
}

func (*Module) PublicVersion(ctx context.Context, s *scoped.Scoped, id, version int64) (PublicContent, error) {
	row, err := liveVersions(s).Where(onsiteformversion.ID(version), onsiteformversion.OnsiteFormID(id)).
		Select(onsiteformversion.FieldContent).Only(ctx)
	if err != nil {
		return PublicContent{}, db.NotFoundAs(err, ErrNotFound)
	}
	return PublicContent{ID: convert.ID[string](id), Version: convert.ID[string](version), Content: row.Content}, nil
}

func liveVersions(s *scoped.Scoped) *ent.OnsiteFormVersionQuery {
	return s.OnsiteFormVersion().Query().Where(
		onsiteformversion.PublicationStateEQ(definitionstate.PublicationStateLive),
		onsiteformversion.PublishedAtNotNil(),
		onsiteformversion.HasOnsiteFormWith(onsiteform.ActivityStateEQ(definitionstate.ActivityStateActive), onsiteform.ArchivedAtIsNil()),
	)
}

func publicAudience(audience onsiteformdef.Audience) PublicAudience {
	switch audience {
	case onsiteformdef.Everyone:
		return PublicEveryone
	case onsiteformdef.Anonymous:
		return PublicAnonymous
	case onsiteformdef.Known, onsiteformdef.InSegment, onsiteformdef.NotInSegment:
	}
	return PublicPersonalized
}
