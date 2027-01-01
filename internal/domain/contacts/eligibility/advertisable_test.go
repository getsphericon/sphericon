package eligibility_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Who may be passed to an Ad platform (ADR 0402): a Contact with an email address or a phone, neither
// suppressed nor unsubscribed from everything, outside the Control group. An Unsubscribe of one
// source says nothing of ads, and no Confirmation is asked for.
func TestAdvertisable(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tt := range map[string]struct {
		workspaceID, contactID int64
		listed                 bool
	}{
		"clean":                        {fixtures.TyrellID, fixtures.TyrellMatrixCleanID, true},
		"confirmed":                    {fixtures.TyrellID, fixtures.TyrellMatrixConfirmedID, true},
		"unsubscribed of Broadcasts":   {fixtures.TyrellID, fixtures.TyrellMatrixUnsubBroadcastsID, true},
		"unsubscribed of Automations":  {fixtures.TyrellID, fixtures.TyrellMatrixUnsubAutomationID, true},
		"suppressed":                   {fixtures.TyrellID, fixtures.TyrellMatrixSuppressedID, false},
		"confirmed and suppressed":     {fixtures.TyrellID, fixtures.TyrellMatrixConfirmedSuppressedID, false},
		"unsubscribed from everything": {fixtures.TyrellID, fixtures.TyrellMatrixUnsubEverythingID, false},
		"a phone alone":                {fixtures.LacunaID, fixtures.ContactLacunaAdaID, true},
		"a suppressed phone":           {fixtures.LacunaID, fixtures.ContactLacunaSuppressedID, false},
		"a lifted Suppression":         {fixtures.LacunaID, fixtures.ContactLacunaCydID, true},
		"neither email nor phone":      {fixtures.LacunaID, fixtures.ContactLacunaTwoChatsID, false},
		"in the Control group":         {fixtures.ControlledID, fixtures.ContactControlledMemberID, false},
		"outside the Control group":    {fixtures.ControlledID, fixtures.ContactControlledOutsiderID, true},
	} {
		listed, err := scoped.New(env.DB, tt.workspaceID).Contact().Query().
			Where(contact.ID(tt.contactID), eligibility.Advertisable()).Exist(t.Context())
		require.NoError(t, err, name)
		assert.Equal(t, tt.listed, listed, name)
	}
}
