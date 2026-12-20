package integrations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// A stored config names its kind: (ADR 0319).
func TestRedactedConfigKind(t *testing.T) {
	cases := map[string]struct {
		config integrations.RedactedConfig
		want   integrations.ConfigKind
	}{
		"a generic sender": {integrations.RedactedConfig{Generic: &integrations.RedactedGeneric{}}, integrations.KindGeneric},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, c.config.Kind())
		})
	}
}
