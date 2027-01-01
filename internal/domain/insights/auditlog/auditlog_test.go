package auditlog_test

import (
	"context"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
)

// An Instance without an Edition's Audit log refuses every read of it, and its
// retention window, as unlicensed: the refusal every surface answers alike.
func TestTheAuditLogOfAnInstanceWithoutItsLicenseIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	log := auditlog.New(nil, testhelper.Module[*workspaces.Module](env))

	_, err := log.Page(t.Context(), s, auditlog.Query{Page: pagination.Params{Page: 1, PageSize: 10}})
	require.ErrorIs(t, err, auditlog.ErrUnlicensed)
	_, err = log.Facets(t.Context(), s)
	require.ErrorIs(t, err, auditlog.ErrUnlicensed)
	_, err = log.Export(t.Context(), s, events.AuditFilter{})
	require.ErrorIs(t, err, auditlog.ErrUnlicensed)
	_, err = log.Retention(t.Context(), s)
	require.ErrorIs(t, err, auditlog.ErrRetentionUnlicensed)
	_, err = log.SetRetention(t.Context(), s, new(int64(1)), new(30))
	require.ErrorIs(t, err, auditlog.ErrRetentionUnlicensed)
	_, err = log.OrganizationPage(t.Context(), fixtures.AcmeOrganizationID, auditlog.OrganizationQuery{Page: pagination.Params{Page: 1, PageSize: 10}})
	require.ErrorIs(t, err, auditlog.ErrUnlicensed)
	_, err = log.OrganizationFacets(t.Context(), fixtures.AcmeOrganizationID)
	require.ErrorIs(t, err, auditlog.ErrUnlicensed)
	_, err = log.OrganizationExport(t.Context(), auditlog.OrganizationExportInput{OrganizationID: fixtures.AcmeOrganizationID})
	require.ErrorIs(t, err, auditlog.ErrUnlicensed)
	assert.Nil(t, env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).RetentionDays, "the window stays unset")
}

// storedLog is the Reader of an Edition whose License has the Audit log and its retention window, over
// the entries it is given.
type storedLog struct {
	licensedReader

	entries []*ent.AuditEntry
}

func (storedLog) RetentionLicensed() bool { return true }

func (l storedLog) List(_ context.Context, _ *scoped.Scoped, _ events.AuditFilter, p pagination.Params) (pagination.Page[*ent.AuditEntry], error) {
	return pagination.NewPage(l.entries, p, len(l.entries)), nil
}

// A customer reads that staff acted and never who, from where or with what: the entry stores them all
// (ADR 0022).
func TestACustomerReadsAStaffMembersEntryWithoutTheirIdentity(t *testing.T) {
	env := testhelper.Setup(t)
	stored := env.Unscoped.AuditEntry.GetX(t.Context(), fixtures.InitechAuditStaffSuspendID)
	require.Equal(t, "Jane Staff", *stored.ActorName)
	require.NotNil(t, stored.IP)
	log := auditlog.New(storedLog{entries: []*ent.AuditEntry{stored}}, nil)

	page, err := log.Page(t.Context(), scoped.New(env.DB, fixtures.InitechID), auditlog.Query{Page: pagination.Params{Page: 1, PageSize: 10}})

	require.NoError(t, err)
	want := auditlog.View{
		ID: stored.ID, OccurredAt: stored.OccurredAt, ActorKind: events.ActorStaff, ActorName: new(events.StaffLabel),
		Action: stored.Action, TargetType: stored.TargetType, TargetID: stored.TargetID, TargetName: stored.TargetName,
	}
	assert.Equal(t, []auditlog.View{want}, page.Items)
}

// A value recorded only to classify the entry did not change, so it is not shown as a change.
func TestAViewShowsOnlyTheFieldsThatChanged(t *testing.T) {
	entry := &ent.AuditEntry{Diff: map[string]any{
		"role":    map[string]any{events.DiffFrom: "member", events.DiffTo: "admin"},
		"channel": map[string]any{events.DiffFrom: "email", events.DiffTo: "email"},
	}}

	shown := auditlog.ViewOf(entry).Diff

	assert.Equal(t, map[string]jx.Raw{"role": jx.Raw(`{"from":"member","to":"admin"}`)}, shown)
}

func TestTheRetentionWindowIsSetReadAndCleared(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	log := auditlog.New(storedLog{}, testhelper.Module[*workspaces.Module](env))

	set, err := log.SetRetention(t.Context(), s, nil, new(90))
	require.NoError(t, err)
	assert.Equal(t, new(90), set.Days)
	read, err := log.Retention(t.Context(), s)
	require.NoError(t, err)
	assert.Equal(t, set, read)

	cleared, err := log.SetRetention(t.Context(), s, new(read.Revision), nil)
	require.NoError(t, err)
	assert.Nil(t, cleared.Days, "the entries are kept")
}

func TestARetentionWindowOutsideTheContractsBoundsIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	log := auditlog.New(storedLog{}, testhelper.Module[*workspaces.Module](env))

	_, err := log.SetRetention(t.Context(), scoped.New(env.DB, fixtures.AcmeID), nil, new(0))

	require.ErrorIs(t, err, validation.ErrOutOfRange)
	assert.Nil(t, env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).RetentionDays, "the window stays unset")
}

// An entry of the Organization audit log names a person without their id, keeps the field that only
// says which token it is about, and reads a staff member as every customer log does.
func TestAnEntryOfTheOrganizationAuditLogIsShownWithPeopleByName(t *testing.T) {
	view := auditlog.OrganizationViewOf(&ent.OrganizationAuditEntry{
		ActorKind: auditactor.Staff, ActorID: new("7"), ActorName: new("Jane Staff"),
		Action: organizationaudit.ActionHandOver,
		Diff: map[string]any{
			"owner": map[string]any{events.DiffFrom: map[string]any{"id": 1, "name": "John"}, events.DiffTo: map[string]any{"id": 2, "name": "Mary"}},
			"name":  map[string]any{events.DiffFrom: "deploy", events.DiffTo: "deploy"},
		},
	})

	assert.Equal(t, events.StaffLabel, *view.Actor.Name)
	assert.Nil(t, view.Actor.ID)
	assert.JSONEq(t, `{"from":"John","to":"Mary"}`, string(view.Diff["owner"]))
	assert.JSONEq(t, `{"from":"deploy","to":"deploy"}`, string(view.Diff["name"]))
}

func TestTheExportOfTheOrganizationAuditLogIsRecordedInIt(t *testing.T) {
	env := testhelper.Setup(t)
	actor := events.SessionActor(1, "John")

	// test writes: the entry an Edition records when it exports the log
	err := organizationaudit.New().Record(t.Context(), env.DB, organizationaudit.RecordInput{
		OrganizationID: fixtures.AcmeOrganizationID, Actor: actor, Entry: organizationaudit.Export(map[string]any{"action": organizationaudit.ActionRename}),
	})
	require.NoError(t, err)

	entries := env.OrganizationAuditEntries(t, fixtures.AcmeOrganizationID, organizationaudit.ActionExport)
	diffs := lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) map[string]any { return e.Diff })
	assert.Equal(t, []map[string]any{{"filter": map[string]any{"action": "organization.rename"}}}, diffs)
}
