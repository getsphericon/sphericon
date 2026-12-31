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
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for name, tc := range map[string]struct {
		contactID, eventID int64
		action             string
		want               siteapi.NilString
	}{
		"an open":                        {fixtures.ContactLiamID, fixtures.EventOpenedKeptSubjectID, "email.opened", siteapi.NewNilString("Welcome to Hexlet")},
		"a complaint":                    {fixtures.ContactLiamID, fixtures.EventComplainedKeptSubjectID, "email.complained", siteapi.NewNilString("Welcome to Hexlet")},
		"a message that kept no subject": {fixtures.ContactEmmaID, fixtures.EventBouncedNoSubjectID, "email.bounced", siteapi.NilString{Null: true}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteEventsListParams{
				WorkspaceID: eid(fixtures.AcmeID), ContactID: siteapi.NewOptEntityID(eid(tc.contactID)), Action: siteapi.NewOptString(tc.action),
			}

			log, err := john.SiteEventsList(t.Context(), params)

			require.NoError(t, err)
			named := eventOf(t, log.Items, tc.eventID)
			assert.Equal(t, tc.want, named.EmailSubject)
		})
	}
}
