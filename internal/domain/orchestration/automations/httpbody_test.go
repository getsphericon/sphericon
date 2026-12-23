package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

func FuzzParseHTTPBody(f *testing.F) {
	f.Add([]byte(`{"coupon":"SAVE"}`), false)
	f.Add([]byte(`{"text":"\u0000"}`), false)
	f.Add([]byte(`[]`), false)
	f.Add([]byte(`{}`), true)
	f.Fuzz(func(t *testing.T, raw []byte, cut bool) {
		body, drop := automations.ParseHTTPBody(webhook.Answer{Body: raw, Cut: cut})
		assert.Equal(t, body == nil, drop != "")
		assert.True(t, !cut || drop == automationstep.BodyTooLarge)
	})
}

// PostgreSQL stores no NUL character, so a body holding one in a key or a value at any depth is
// dropped. The six characters \u0000 written out as text are no NUL, and the body is kept.
func TestOnlyARealNULDropsAnHTTPBody(t *testing.T) {
	for name, c := range map[string]struct {
		raw     string
		body    map[string]any
		dropped automationstep.BodyDropped
	}{
		"the text in a value":            {`{"code":"a\\u0000"}`, map[string]any{"code": `a\u0000`}, ""},
		"the text in a key":              {`{"a\\u0000":1}`, map[string]any{`a\u0000`: float64(1)}, ""},
		"a NUL in a nested value":        {`{"a":[{"b":"\u0000"}]}`, nil, automationstep.BodyNotJSON},
		"a NUL in a nested key":          {`{"a":[{"\u0000":1}]}`, nil, automationstep.BodyNotJSON},
		"a backslash, then a NUL itself": {`{"a":"\\\u0000"}`, nil, automationstep.BodyNotJSON},
	} {
		t.Run(name, func(t *testing.T) {
			body, dropped := automations.ParseHTTPBody(webhook.Answer{Body: []byte(c.raw)})

			assert.Equal(t, c.body, body)
			assert.Equal(t, c.dropped, dropped)
		})
	}
}
