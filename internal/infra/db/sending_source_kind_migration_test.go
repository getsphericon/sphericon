package db_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Sending source stored as the text `automation:<id>` before it was typed reads back as the same
// source after the migration: an opt-out of one Automation still opts out of that Automation only,
// and an address that left two Automations keeps both opt-outs.
func TestTheSendingSourceMigrationKeepsEverySource(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "sending_source_kind", filepath.Join("testdata", "sending_source_kind"))

	_, err := db.Migrate(t.Context(), sqlDB)
	require.NoError(t, err)

	client := poolClient(sqlDB)
	ctx := t.Context()
	unsubs, err := client.Unsubscribe.Query().Order(ent.Asc(unsubscribe.FieldID)).All(ctx)
	require.NoError(t, err)
	optedOut := make([]sendingsource.Source, 0, len(unsubs))
	for _, u := range unsubs {
		src, err := sendingsource.Of(u.SendingSource, u.AutomationID)
		require.NoError(t, err)
		optedOut = append(optedOut, src)
	}
	assert.Equal(t, []sendingsource.Source{
		sendingsource.Automation(5), sendingsource.Automation(7), sendingsource.Broadcasts(), sendingsource.Everything(),
	}, optedOut)

	stamps, err := client.ConsentStamp.Query().Order(ent.Asc(consentstamp.FieldID)).All(ctx)
	require.NoError(t, err)
	stamped := make([]sendingsource.Source, 0, len(stamps))
	for _, st := range stamps {
		src, err := sendingsource.Of(st.SendingSource, st.AutomationID)
		require.NoError(t, err)
		stamped = append(stamped, src)
	}
	assert.Equal(t, []sendingsource.Source{sendingsource.Automation(5), sendingsource.Everything()}, stamped)

	messages, err := client.OutboundMessage.Query().Order(ent.Asc(outboundmessage.FieldID)).All(ctx)
	require.NoError(t, err)
	sent := make([]sendingsource.Kind, 0, len(messages))
	for _, m := range messages {
		require.NotNil(t, m.SendingSource)
		sent = append(sent, *m.SendingSource)
	}
	assert.Equal(t, []sendingsource.Kind{sendingsource.KindAutomation, sendingsource.KindBroadcasts}, sent)

	events, err := client.Event.Query().Order(ent.Asc(event.FieldID)).All(ctx)
	require.NoError(t, err)
	named := make([]any, 0, len(events))
	for _, e := range events {
		named = append(named, e.Properties["sendingSource"])
	}
	assert.Equal(t, []any{"automation", "broadcasts"}, named)
}
