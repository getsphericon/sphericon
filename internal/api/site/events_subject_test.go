package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An email Event names the email it is about: the feed returns the subject its Outbound message
// kept, and none for an Event whose message kept none (#899).
func TestSiteEventsListNamesTheEmailAnEventIsAbout(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// The Workspace's log is longer than a page, so each Event is read by its action.
	byID := map[siteapi.EntityID]siteapi.SiteEventResource{}
	for _, action := range []string{"email.opened", "email.complained", "email.bounced"} {
		page, err := c.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			PageSize:    siteapi.NewOptInt32(100),
			Action:      siteapi.NewOptString(action),
		})
		require.NoError(t, err)
		for _, e := range page.Items {
			byID[e.ID] = e
		}
	}
	opened, found := byID[testhelper.EID[siteapi.EntityID](fixtures.EventOpenedKeptSubjectID)]
	require.True(t, found, "the opened Event is on the page")
	subject, has := opened.EmailSubject.Get()
	assert.True(t, has)
	assert.Equal(t, "Welcome to Hexlet", subject)

	complained, found := byID[testhelper.EID[siteapi.EntityID](fixtures.EventComplainedKeptSubjectID)]
	require.True(t, found, "the complaint is on the page")
	subject, has = complained.EmailSubject.Get()
	assert.True(t, has)
	assert.Equal(t, "Welcome to Hexlet", subject)

	bounced, found := byID[testhelper.EID[siteapi.EntityID](fixtures.EventBouncedNoSubjectID)]
	require.True(t, found, "the bounced Event is on the page")
	_, has = bounced.EmailSubject.Get()
	assert.False(t, has, "a message that kept no subject names nothing")
}
