package contacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestPreferenceReadsWhetherAContactHoldsTheDestination(t *testing.T) {
	env := testhelper.Setup(t)
	reads := contacts.NewDestinationReads()
	cases := []struct {
		workspaceID int64
		channel     channels.Channel
		dest        string
		want        bool
	}{
		{fixtures.AcmeID, channels.Email, fixtures.ContactAliceEmail, true},
		{fixtures.GlobexID, channels.Email, fixtures.ContactAliceEmail, false},
		{fixtures.LacunaID, channels.SMS, fixtures.ContactLacunaBeaPhone, true},
		{fixtures.AcmeID, channels.SMS, fixtures.ContactLacunaBeaPhone, false},
		{fixtures.JtTelegramID, channels.Telegram, fixtures.BindingJtTelegramBothBotsOnADestination, true},
		{fixtures.AcmeID, channels.Telegram, fixtures.BindingJtTelegramBothBotsOnADestination, false},
	}
	for _, c := range cases {
		held, err := reads.Holds(t.Context(), scoped.New(env.DB, c.workspaceID), linktarget.Unsubscribe{Channel: c.channel, Destination: c.dest})
		require.NoError(t, err)
		assert.Equal(t, c.want, held)
	}
}
