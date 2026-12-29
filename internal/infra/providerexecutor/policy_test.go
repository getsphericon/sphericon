package providerexecutor_test

import (
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

func TestPolicyAllowsTheListedProvidersAndTheOptedInExperimentalOnes(t *testing.T) {
	const stable, experimental = integrationv1.Maturity_MATURITY_STABLE, integrationv1.Maturity_MATURITY_EXPERIMENTAL
	cases := map[string]struct {
		allowed, optIn []string
		maturity       integrationv1.Maturity
		allows, optsIn bool
	}{
		"no list":                             {maturity: stable, allows: true, optsIn: true},
		"an empty list":                       {allowed: []string{}, maturity: stable, optsIn: true},
		"a listed Provider":                   {allowed: []string{"vonage"}, maturity: stable, allows: true, optsIn: true},
		"an unlisted Provider":                {allowed: []string{"Other"}, maturity: stable, optsIn: true},
		"an experimental one without opt-in":  {maturity: experimental, allows: true},
		"an experimental one with the opt-in": {optIn: []string{"vonage"}, maturity: experimental, allows: true, optsIn: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			policy := providerexecutor.Policy{Allowed: tc.allowed, Experimental: tc.optIn}
			allows := policy.Allows("vonage")
			assert.Equal(t, tc.allows, allows)
			optsIn := policy.OptedIn(manifest("vonage", 1, tc.maturity))
			assert.Equal(t, tc.optsIn, optsIn)
		})
	}
}
