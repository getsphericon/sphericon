package outboundmessages_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/libs/sms"
)

// The unsubscribe link of a rendered SMS counts whole, as a send never shortens it, and every other link
// counts as its short one.
func TestTheUnsubscribeLinkOfARenderedSMSCountsWhole(t *testing.T) {
	env := testhelper.Setup(t)
	link, err := testhelper.Module[*outboundmessages.Module](env).LongestUnsubscribeURL(t.Context(), scoped.New(env.DB, fixtures.AcmeID), channels.SMS)
	require.NoError(t, err)
	long := "https://blog.example.com/" + strings.Repeat("a", 2000)
	vars := map[string]any{"unsubscribe_url": link, "link": long}
	room := 1600 - len(link)

	fits := outboundmessages.SMSContent{Text: strings.Repeat("a", room-31) + " {{ link }}{{ unsubscribe_url }}"}.CheckRendered(vars, 30)
	over := outboundmessages.SMSContent{Text: strings.Repeat("a", room+1) + "{{ unsubscribe_url }}"}.CheckRendered(vars, 30)

	require.NoError(t, fits)
	var tooLong *sms.TooLongError
	require.ErrorAs(t, over, &tooLong)
	assert.Equal(t, 1601, tooLong.Size.Characters)
}
