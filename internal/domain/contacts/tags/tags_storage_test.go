package tags_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// closedClient is an ent client, and a bus, whose database is gone: every query fails.
func closedClient(t *testing.T) (*ent.Client, *events.Bus) {
	t.Helper()
	sqlDB := testhelper.ClosedDB(t)
	return entclient.Core.New(sqlDB), events.New(entclient.Core.New(sqlDB), time.Now, app.EventRegistry())
}

// A storage failure surfaces as the underlying error: it is never mistaken for a
// missing contact, an invalid name, or an empty catalogue.
func TestStorageFailuresSurfaceAsErrors(t *testing.T) {
	client, bus := closedClient(t)
	m := tags.New()
	c := contacts.New(bus, m, confirmations.New(bus, unsubscribes.New(bus), time.Now), unsubscribes.New(bus), nil, time.Now)
	ctx := t.Context()
	wsID := scoped.New(client, fixtures.AcmeID)

	_, err := m.List(ctx, wsID, "", pagination.Params{Page: 1, PageSize: 10})
	require.ErrorContains(t, err, "database is closed")

	_, err = m.ForContact(ctx, wsID, fixtures.ContactAliceID, pagination.Params{Page: 1, PageSize: 10})
	require.ErrorContains(t, err, "database is closed")
	require.NotErrorIs(t, err, tags.ErrContactNotFound)

	// test writes: the tag apply is the operation under test: a failing storage must surface as an error
	_, err = c.ApplyTag(ctx, wsID, fixtures.ContactAliceID, "vip")
	require.ErrorContains(t, err, "database is closed")
	require.NotErrorIs(t, err, tags.ErrContactNotFound)

	// test writes: the tag removal is the operation under test: a failing storage must surface as an error
	err = c.RemoveTag(ctx, wsID, fixtures.ContactAliceID, "vip")
	require.ErrorContains(t, err, "database is closed")
	assert.NotErrorIs(t, err, tags.ErrContactNotFound)
}
