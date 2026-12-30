package sources_test

import (
	"net/http"
	"sync"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// eventsOf is the actions of the Events (but the contact.created of the Contact itself) recorded on the Contact of subjectID, in order.
func eventsOf(t *testing.T, env *testhelper.TestEnv, subjectID string) []string {
	t.Helper()
	c := starkContact(t, env, subjectID)
	rows, err := env.DB.Scoped(fixtures.StarkID).Event().Query().Where(event.ContactID(c.ID), event.ActionNEQ("contact.created")).Order(ent.Asc(event.FieldID)).All(t.Context())
	require.NoError(t, err)
	out := make([]string, len(rows))
	for i, e := range rows {
		out[i] = e.Action
	}
	return out
}

// eventSourceSubjects are the Subject IDs of the Contacts of source event_source, in order.
func eventSourceSubjects(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	ids, err := env.DB.Scoped(fixtures.StarkID).Contact().Query().Where(contact.CreatedViaEQ(createdvia.EventSource)).
		Order(ent.Asc(contact.FieldID)).Select(contact.FieldSubjectID).Strings(t.Context())
	require.NoError(t, err)
	return ids
}

func TestATrackOfAnUnknownUserCreatesItsContactAsAClaimAndRecordsTheEventOnIt(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))

	deliverSegmentOK(t, env, "track_new_user_email")
	c := starkContact(t, env, "user-grace")
	assert.Equal(t, createdvia.EventSource, c.CreatedVia)
	assert.Equal(t, "grace.hopper@example.com", c.Email.String())
	got := eventsOf(t, env, "user-grace")
	assert.Equal(t, []string{"Course Started"}, got)
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Equal(t, []string{"accepted"}, outcomes)
}

func TestATrackOfAnUnknownUserLeavesOffAnEmailAtADomainWithoutMail(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))

	deliverSegmentOK(t, env, "track_new_user_no_mail_domain")
	c := starkContact(t, env, "user-edsger")
	assert.Nil(t, c.Email)
	got := eventsOf(t, env, "user-edsger")
	assert.Equal(t, []string{"Course Started"}, got)
}

func TestATrackOfAnUnknownUserWithoutAnEmailCreatesItsContactAlone(t *testing.T) {
	env := setup(t)

	deliverSegmentOK(t, env, "track_unknown_user")
	c := starkContact(t, env, "nobody-has-this-id")
	assert.Equal(t, createdvia.EventSource, c.CreatedVia)
	assert.Nil(t, c.Email)
}

func TestAPageAndAScreenOfAnUnknownUserCreateItsContact(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))

	deliverSegmentOK(t, env, "screen_new_user")
	screened := starkContact(t, env, "user-screen")
	assert.Equal(t, createdvia.EventSource, screened.CreatedVia)
	got := eventsOf(t, env, "user-screen")
	assert.Equal(t, []string{"screen.view"}, got)
}

func TestTwoTracksOfTheSameNewUserMakeOneContact(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))

	for _, message := range []string{"track_new_user_email", "track_new_user_again"} {
		deliverSegmentOK(t, env, message)
	}

	subjects := eventSourceSubjects(t, env)
	assert.Equal(t, []string{"user-grace"}, subjects)
	got := eventsOf(t, env, "user-grace")
	assert.Equal(t, []string{"Course Started", "Course Finished"}, got)
}

func TestTracksOfTheSameNewUserAtOnceMakeOneContact(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))
	codes := make([]int, 2)

	messages := []string{"track_new_user_email", "track_new_user_again"}
	bodies := lo.Map(messages, func(message string, _ int) string { return recorded(t, "segment", message) })
	var wg sync.WaitGroup
	for i, body := range bodies {
		wg.Go(func() {
			codes[i] = deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body}).Code
		})
	}
	wg.Wait()

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, codes)
	subjects := eventSourceSubjects(t, env)
	assert.Equal(t, []string{"user-grace"}, subjects)
	got := eventsOf(t, env, "user-grace")
	assert.ElementsMatch(t, []string{"Course Started", "Course Finished"}, got)
}

func TestAnIdentifyAfterATrackOfANewUserFillsTheContactsEmptyAttributes(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))
	deliverSegment(t, env, "track_unknown_user")

	deliverSegmentOK(t, env, "identify_after_track")
	c := starkContact(t, env, "nobody-has-this-id")
	assert.Equal(t, "Ada", *c.FirstName)
	assert.Nil(t, c.Email, "a claim moves no alias key onto a Contact that exists (ADR 0171)")
	assert.Equal(t, createdvia.EventSource, c.CreatedVia)
}
