package condition_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Condition field per Channel reads the Contact's Engagement tracking consent as recorded (ADR
// 0120): granted, denied or not set, live.

// tracking is an engagementTracking leaf on channel.
func tracking(channel string, test leaf) leaf {
	return leaf{"kind": "engagementTracking", "channel": channel, "test": test}
}

// consentConditions compiles Segments of one leaf each in a Workspace and lists who they match.
type consentConditions struct {
	t   *testing.T
	env *testhelper.TestEnv
	ws  int64
}

// matching is the ids of the Workspace's Contacts the Segment of l matches.
func (c consentConditions) matching(l leaf) []int64 {
	c.t.Helper()
	ctx := context.Background()
	s := c.env.DB.Scoped(c.ws)
	p, err := condition.New(time.Now).Compile(ctx, s, segmentOf(l))
	require.NoError(c.t, err)
	ids, err := s.Contact().Query().Where(p).IDs(ctx)
	require.NoError(c.t, err)
	return ids
}

// everyone is the ids of every Contact of the Workspace.
func (c consentConditions) everyone() []int64 {
	c.t.Helper()
	ids, err := c.env.DB.Scoped(c.ws).Contact().Query().IDs(context.Background())
	require.NoError(c.t, err)
	return ids
}

// Email reads the consent of the Contact's address: a refused one is denied, a granted one granted,
// and one with nothing recorded, like a Contact with no email, is not set. granted, denied and not
// set split every Contact, and neq is the complement of eq.
func TestAnEmailTrackingConsentConditionReadsTheContactsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := consentConditions{t: t, env: env, ws: fixtures.TrackSplitID}

	denied := c.matching(tracking("email", text("eq", "denied")))
	granted := c.matching(tracking("email", text("eq", "granted")))
	notSet := c.matching(tracking("email", presence("notSet")))
	set := c.matching(tracking("email", presence("set")))
	notDenied := c.matching(tracking("email", text("neq", "denied")))
	everyone := c.everyone()

	assert.Equal(t, []int64{fixtures.TrackSplitAliceID}, denied)
	assert.Equal(t, []int64{fixtures.TrackSplitBobID}, granted)
	assert.Contains(t, notSet, int64(fixtures.TrackSplitLiamID), "nothing recorded")
	assert.Contains(t, notSet, int64(fixtures.TrackSplitNoEmailID), "no email")
	assert.ElementsMatch(t, []int64{fixtures.TrackSplitAliceID, fixtures.TrackSplitBobID}, set)
	assert.ElementsMatch(t, everyone, append(append(append([]int64{}, denied...), granted...), notSet...), "the three split every Contact")
	assert.ElementsMatch(t, lo.Without(everyone, fixtures.TrackSplitAliceID), notDenied)
}

// The consent is read as recorded: a Workspace whose default is not to track reads the same, and a
// Contact whose email is not tracked by the default alone is not set.
func TestATrackingConsentConditionIgnoresTheWorkspacesDefault(t *testing.T) {
	env := testhelper.Setup(t)
	c := consentConditions{t: t, env: env, ws: fixtures.TrackOffID}

	denied := c.matching(tracking("email", text("eq", "denied")))
	notSet := c.matching(tracking("email", presence("notSet")))

	assert.Equal(t, []int64{fixtures.TrackOffAliceID}, denied)
	assert.Contains(t, notSet, int64(fixtures.TrackOffLiamID))
}

// SMS reads the consent of the Contact's phone, as it was typed in any form of the number.
func TestAnSMSTrackingConsentConditionReadsTheContactsPhone(t *testing.T) {
	env := testhelper.Setup(t)
	c := consentConditions{t: t, env: env, ws: fixtures.TrackSmsID}
	// test writes: the refusal is recorded under the number typed in another form, which the condition must read as Tess's phone
	_, err := testhelper.Module[*engagementtracking.Module](env).Record(context.Background(), env.DB.Scoped(fixtures.TrackSmsID), engagementtracking.RecordInput{
		Channel: channels.SMS, Destination: "+1 415 555 0810", State: engagementtracking.Denied, Provenance: engagementtracking.Imported,
	})
	require.NoError(t, err)

	denied := c.matching(tracking("sms", text("eq", "denied")))
	emailDenied := c.matching(tracking("email", text("eq", "denied")))
	notSet := c.matching(tracking("sms", presence("notSet")))

	assert.Equal(t, []int64{fixtures.TrackSmsTexterID}, denied)
	assert.Empty(t, emailDenied, "each Destination keeps its own choice")
	assert.ElementsMatch(t, lo.Without(c.everyone(), fixtures.TrackSmsTexterID), notSet)
}

// Telegram reads the Contact's own chats: denied when any is denied, granted when every one is
// granted, and not set while one has nothing recorded or the Contact has none.
func TestATelegramTrackingConsentConditionReadsEveryChatOfTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	// readings is who reads as refused, as granted and as not set, in a Workspace of two Contacts:
	// Tara in two chats and Otis in one, with the consents each Workspace records.
	type readings struct{ refused, agreed, unset []int64 }
	read := func(ws int64) readings {
		t.Helper()
		c := consentConditions{t: t, env: env, ws: ws}
		return readings{
			refused: c.matching(tracking("telegram", text("eq", "denied"))),
			agreed:  c.matching(tracking("telegram", text("eq", "granted"))),
			unset:   c.matching(tracking("telegram", presence("notSet"))),
		}
	}
	everyone := consentConditions{t: t, env: env, ws: fixtures.DuffID}.everyone()

	nothing := read(fixtures.DuffID)
	oneOfTwo := read(fixtures.TgOneOfTwoID)
	both := read(fixtures.TgBothGrantedID)
	oneDenied := read(fixtures.TgOneDeniedID)

	two, one := int64(fixtures.ContactTgOneDeniedTaraID), int64(fixtures.ContactTgOneDeniedOtisID)
	assert.Empty(t, nothing.refused)
	assert.Empty(t, nothing.agreed)
	assert.ElementsMatch(t, everyone, nothing.unset)
	assert.Empty(t, oneOfTwo.agreed, "one chat of two has nothing recorded")
	assert.Contains(t, oneOfTwo.unset, int64(fixtures.ContactTgOneOfTwoTaraID))
	assert.Equal(t, []int64{int64(fixtures.ContactTgBothGrantedTaraID)}, both.agreed)
	assert.Equal(t, []int64{two}, oneDenied.refused, "one chat denied of two")
	assert.Empty(t, oneDenied.agreed)
	assert.ElementsMatch(t, []int64{one}, oneDenied.unset, "a Contact whose chat has nothing recorded")
}

// A chat of a Contact's Visitor is not the Contact's (ADR 0171): its refusal leaves the Contact's
// consent not set.
func TestATelegramTrackingConsentConditionLeavesAVisitorsChatOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := consentConditions{t: t, env: env, ws: fixtures.TgVisitorID}

	denied := c.matching(tracking("telegram", text("eq", "denied")))

	assert.Equal(t, []int64{fixtures.TgVisitorLiamID}, denied)
}

// What a consent cannot be compared with is refused: a text operator other than eq and neq, a value
// that is no state. (A Channel that takes no consent, or a test of another kind, the contract's
// schema refuses already.)
func TestATrackingConsentConditionRefusesWhatItCannotRead(t *testing.T) {
	env := testhelper.Setup(t)
	refusals := []string{
		`{"kind":"group","combinator":"and","entries":[{"kind":"engagementTracking","channel":"email","test":{"kind":"text","operator":"contains","value":"denied"}}]}`,
		`{"kind":"group","combinator":"and","entries":[{"kind":"engagementTracking","channel":"email","test":{"kind":"text","operator":"eq","value":"default"}}]}`,
	}

	for _, def := range refusals {
		err := validate(t, env, def)
		require.Error(t, err, def)
	}
	err := validate(t, env, `{"kind":"group","combinator":"and","entries":[{"kind":"engagementTracking","channel":"sms","test":{"kind":"text","operator":"neq","value":"granted"}}]}`)
	require.NoError(t, err)
}
