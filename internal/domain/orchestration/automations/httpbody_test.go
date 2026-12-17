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
