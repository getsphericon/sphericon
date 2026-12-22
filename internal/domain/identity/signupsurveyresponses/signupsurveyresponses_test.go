package signupsurveyresponses_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/identity/signupsurveyresponses"
)

func TestTheSurveyIsOnOnlyWithTheSwitchAndTheLicense(t *testing.T) {
	cases := map[string]struct {
		requested, licensed bool
		on                  bool
	}{
		"switch and license":     {requested: true, licensed: true, on: true},
		"switch without license": {requested: true, licensed: false, on: false},
		"license without switch": {requested: false, licensed: true, on: false},
		"neither":                {requested: false, licensed: false, on: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			on := signupsurveyresponses.Enabled(c.requested, c.licensed, slog.New(slog.DiscardHandler))

			assert.Equal(t, c.on, on)
		})
	}
}
