package newsender_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/newsender"
)

func TestWhyAnAccountTakesNoNewSender(t *testing.T) {
	cases := map[string]struct {
		account newsender.Account
		blocker newsender.Blocker
	}{
		"an account with room":                          {newsender.Account{ProviderAvailable: true}, newsender.None},
		"a second sender of a Provider that takes many": {newsender.Account{ProviderAvailable: true, HasSender: true}, newsender.None},
		"the first sender of a Provider that takes one": {newsender.Account{ProviderAvailable: true, OneSender: true}, newsender.None},
		"a second sender of a Provider that takes one":  {newsender.Account{ProviderAvailable: true, OneSender: true, HasSender: true}, newsender.HasSender},
		"a paused account":                              {newsender.Account{ProviderAvailable: true, Paused: true}, newsender.Paused},
		"a paused account that has its only sender":     {newsender.Account{ProviderAvailable: true, Paused: true, OneSender: true, HasSender: true}, newsender.Paused},
		"a paused account of a Provider not available":  {newsender.Account{Paused: true}, newsender.ProviderUnavailable},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.blocker, newsender.Of(tc.account))
		})
	}
}
