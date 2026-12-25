package i18n_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// A stored text reads in any language what the text it was made of reads there: its message, its
// arguments, the number that picks a plural form and the texts inside it are all kept.
func TestAStoredTextReadsAsTheTextItWasMadeOf(t *testing.T) {
	form := &validation.FieldsError{}
	form.Add("name", i18n.ID{}, i18n.Msg(i18n.ErrorsIntegrationFieldRequired, nil))
	form.Add("url", i18n.ID{}, i18n.Msg(i18n.ErrorsIntegrationFieldRequired, nil))
	refusal := validation.Refuse("events: rejected", i18n.ErrorsEventRejected)
	cases := map[string]i18n.Text{
		"a plural message":   i18n.Msg(i18n.ReasonsMaxActions, map[string]any{"Count": 1000000, "Got": 2}),
		"a text argument":    i18n.Msg(i18n.ReasonsAction, map[string]any{"Number": 2, "Why": i18n.Msg(i18n.ErrorsEventRejected, nil)}),
		"a list":             i18n.List(i18n.Raw("a"), i18n.Raw("b")),
		"a refusal":          validation.TextOf(refusal),
		"a detailed refusal": validation.TextOf(refusal.With(i18n.Msg(i18n.ErrorsNameEmpty, nil))),
		"a form":             validation.FormDetail(form),
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			data, err := json.Marshal(i18n.Store(text))
			require.NoError(t, err)

			var stored i18n.Stored
			require.NoError(t, json.Unmarshal(data, &stored))

			assert.Equal(t, text.In(i18n.English), stored.In(i18n.English))
			assert.Equal(t, text.In(i18n.Russian), stored.In(i18n.Russian))
		})
	}
}
