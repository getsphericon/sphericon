// Package adaudiences is the Ad audiences (ADR 0402, GLOSSARY "Ad audience"): a list at an Ad
// platform kept in step with the people of one Segment version, through a Connection. It owns what
// the app keeps of each, the Member's operations on it and the calls of the platform, and keeps no
// record of who was sent.
package adaudiences

import (
	"context"
	"crypto/rand"
	"strings"
	"time"
	"unicode/utf8"

	providerexec "github.com/getsphericon/integrations"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Domain errors returned by Module. Callers match with errors.Is.
var (
	// ErrNotFound: the Segment has no such Ad audience.
	ErrNotFound = validation.NotFound("adaudiences: ad audience not found", i18n.ErrorsAdAudienceNotFound)
	// ErrStatementRequired: nobody stated that these people may be passed on for advertising.
	ErrStatementRequired = validation.RefuseField(fieldname.StatementAccepted, "adaudiences: statement required", i18n.ErrorsAdAudienceStatementRequired)
	errExists            = validation.Conflict("adaudiences: the segment has an ad audience in this connection", i18n.ErrorsAdAudienceExists)
	errVersionChanged    = validation.ConflictField(fieldname.SegmentVersion, "adaudiences: not the segment's latest version", i18n.ErrorsAdAudienceVersionChanged)
	errRemoving          = validation.Conflict("adaudiences: the ad audience is being turned off", i18n.ErrorsAdAudienceRemoving)
	errStopped           = validation.Conflict("adaudiences: the platform no longer has the list", i18n.ErrorsAdAudienceStopped)
	errNotAdPlatform     = validation.RefuseField(fieldname.ConnectionID, "adaudiences: not an ad platform connection", i18n.ErrorsAdAudienceConnection)
)

var _ = db.Declare(
	db.Fault("adaudience_workspace_id_connection_id_segment_id", "an Ad audience is read and made under the Workspace lock"),
)

const (
	// retryAfter is when a call that failed is made again, and when the state of a list the platform
	// still processes is read again.
	retryAfter = time.Hour
	// removalRetryAfter is when a deletion the platform refused is tried again.
	removalRetryAfter = 24 * time.Hour
	// maxNameRunes is what a platform may refuse to be exceeded by a name.
	maxNameRunes = 200
	// nameSuffixLength is the random end of a name, which makes it its own.
	nameSuffixLength = 12
)

// Module is the Ad audiences of the Workspaces.
type Module struct {
	bus         *events.Bus
	now         func() time.Time
	connections *connections.Module
	catalog     *providercatalog.Module
	segments    *segments.Module
	users       *users.Module
	executor    providerexec.Executor
}

// Deps are the services the Module is built over.
type Deps struct {
	Bus         *events.Bus
	Now         func() time.Time
	Connections *connections.Module
	Catalog     *providercatalog.Module
	Segments    *segments.Module
	Users       *users.Module
	Executor    providerexec.Executor
}

// New builds the module.
func New(deps Deps) *Module {
	return &Module{
		bus: deps.Bus, now: deps.Now, connections: deps.Connections, catalog: deps.Catalog,
		segments: deps.Segments, users: deps.Users, executor: deps.Executor,
	}
}

// Hold is why nothing is sent for an Ad audience, so that people who left stay in its list.
type Hold string

const (
	// HoldPaused is a paused Connection.
	HoldPaused Hold = "connectionPaused"
	// HoldRefused is a Connection whose credentials the platform refuses.
	HoldRefused Hold = "connectionRefused"
	// HoldSettings is a Connection whose stored settings the app cannot use.
	HoldSettings Hold = "connectionSettings"
)

// Audience is an Ad audience as it reads.
type Audience struct {
	// Row has its Segment version loaded.
	Row            *ent.AdAudience
	ConnectionName string
	Platform       Platform
	// Hold is empty while calls go out.
	Hold Hold
	// StatedBy is the email of the User who stated the ground, nil once that User is deleted.
	StatedBy *emailaddress.Address
}

// ListMayStand says whether the platform may keep a list of the audience.
func (a Audience) ListMayStand() bool {
	return a.Row.ExternalID != "" || a.Row.CallState == adaudiencestate.CallUnanswered
}

// Platform is the Ad platform of a Connection. MinimumMembers is 0 when the Instance no longer has
// its adapter.
type Platform struct {
	ProviderID     providers.ID
	Name           string
	MinimumMembers int
}

// Choice is a Connection an Ad audience can be turned on in.
type Choice struct {
	ConnectionID int64
	Name         string
	Platform     Platform
}

// Listing is the Ad audiences of a Segment and the Connections to an Ad platform.
type Listing struct {
	Items []Audience
	// Connections are the Workspace's Connections to an Ad platform, those in Items included.
	Connections []Choice
}

// OfSegment is an Ad audience with the Segment whose people it holds.
type OfSegment struct {
	Audience

	SegmentName string
}

// ListOfConnection returns the Ad audiences of the Connection, of whatever Segments, in id order, or
// connections.ErrNotFound.
func (m *Module) ListOfConnection(ctx context.Context, s *scoped.Scoped, connectionID int64) ([]OfSegment, error) {
	if _, err := m.connections.Get(ctx, s, connectionID); err != nil {
		return nil, err
	}
	rows, err := s.AdAudience().Query().Where(adaudience.ConnectionID(connectionID)).
		WithSegmentVersion().WithSegment(func(q *ent.SegmentQuery) { q.Select(segment.FieldName) }).
		Order(ent.Asc(adaudience.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	items, err := m.audiences(ctx, s, rows)
	if err != nil {
		return nil, err
	}
	return lo.Map(items, func(a Audience, _ int) OfSegment {
		return OfSegment{Audience: a, SegmentName: a.Row.Edges.Segment.Name}
	}), nil
}

// Key names an Ad audience of a Segment.
type Key struct{ SegmentID, ID int64 }

// List returns the Ad audiences of the Segment, in id order, or segments.ErrNotFound.
func (m *Module) List(ctx context.Context, s *scoped.Scoped, segmentID int64) (Listing, error) {
	if _, err := m.segments.Get(ctx, s, segmentID); err != nil {
		return Listing{}, err
	}
	platforms, err := m.platforms(ctx)
	if err != nil {
		return Listing{}, err
	}
	rows, err := s.AdAudience().Query().Where(adaudience.SegmentID(segmentID)).
		WithSegmentVersion().Order(ent.Asc(adaudience.FieldID)).All(ctx)
	if err != nil {
		return Listing{}, err
	}
	items, err := m.audiences(ctx, s, rows)
	if err != nil {
		return Listing{}, err
	}
	accounts, err := s.Connection().Query().Where(connection.ProviderIDIn(lo.Keys(platforms)...)).
		Order(ent.Asc(connection.FieldName), ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldName, connection.FieldProviderID).All(ctx)
	if err != nil {
		return Listing{}, err
	}
	return Listing{Items: items, Connections: lo.Map(accounts, func(c *ent.Connection, _ int) Choice {
		return Choice{ConnectionID: c.ID, Name: c.Name, Platform: platforms[c.ProviderID]}
	})}, nil
}

// Get returns one Ad audience of the Segment.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, key Key) (Audience, error) {
	row, err := readRow(ctx, s, key)
	if err != nil {
		return Audience{}, err
	}
	items, err := m.audiences(ctx, s, []*ent.AdAudience{row})
	if err != nil {
		return Audience{}, err
	}
	if len(items) == 0 {
		return Audience{}, ErrNotFound
	}
	return items[0], nil
}

func readRow(ctx context.Context, s *scoped.Scoped, key Key) (*ent.AdAudience, error) {
	row, err := s.AdAudience().Query().Where(adaudience.ID(key.ID), adaudience.SegmentID(key.SegmentID)).WithSegmentVersion().Only(ctx)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// platforms is the Ad platforms the Instance has, by Provider.
func (m *Module) platforms(ctx context.Context) (map[providers.ID]Platform, error) {
	entries, err := m.catalog.Entries(ctx)
	if err != nil {
		return nil, err
	}
	out := map[providers.ID]Platform{}
	for i := range entries {
		if entry := &entries[i]; entry.TakesAdAudiences() {
			out[entry.ProviderID] = Platform{ProviderID: entry.ProviderID, Name: entry.DisplayName, MinimumMembers: entry.AdAudiences.MinimumMembers}
		}
	}
	return out, nil
}

// audiences reads what rows say beside their own columns, in one read of each kind.
func (m *Module) audiences(ctx context.Context, s *scoped.Scoped, rows []*ent.AdAudience) ([]Audience, error) {
	platforms, err := m.platforms(ctx)
	if err != nil {
		return nil, err
	}
	accounts, err := s.Connection().Query().
		Where(connection.IDIn(lo.Map(rows, func(r *ent.AdAudience, _ int) int64 { return r.ConnectionID })...)).
		Select(connection.FieldID, connection.FieldName, connection.FieldProviderID, connection.FieldPaused).
		WithProviderState().All(ctx)
	if err != nil {
		return nil, err
	}
	byID := lo.KeyBy(accounts, func(c *ent.Connection) int64 { return c.ID })
	staters, err := m.users.EmailsOf(ctx, lo.FilterMap(rows, func(r *ent.AdAudience, _ int) (int64, bool) {
		return lo.FromPtr(r.StatedBy), r.StatedBy != nil
	}))
	if err != nil {
		return nil, err
	}
	return lo.FilterMap(rows, func(r *ent.AdAudience, _ int) (Audience, bool) {
		account, ok := byID[r.ConnectionID]
		if !ok {
			// The Connection went since the rows were read, and its audiences with it.
			return Audience{}, false
		}
		platform, ok := platforms[account.ProviderID]
		if !ok {
			platform = Platform{ProviderID: account.ProviderID, Name: string(account.ProviderID)}
		}
		out := Audience{Row: r, ConnectionName: account.Name, Platform: platform, Hold: holdOf(account)}
		if email, ok := staters[lo.FromPtr(r.StatedBy)]; ok {
			out.StatedBy = &email
		}
		return out, true
	}), nil
}

func holdOf(account *ent.Connection) Hold {
	state := account.Edges.ProviderState
	switch {
	case account.Paused:
		return HoldPaused
	case state != nil && state.SettingsStoppedAt != nil:
		return HoldSettings
	case state != nil && state.ProviderRefusedAt != nil:
		return HoldRefused
	}
	return ""
}

// platformName is the Segment's name cut to fit, with a random end that makes it the audience's own.
func platformName(segmentName string) string {
	suffix := " " + strings.ToLower(rand.Text()[:nameSuffixLength])
	room := maxNameRunes - utf8.RuneCountInString(suffix)
	if runes := []rune(segmentName); len(runes) > room {
		segmentName = string(runes[:room])
	}
	return segmentName + suffix
}
