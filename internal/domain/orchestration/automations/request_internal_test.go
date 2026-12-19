package automations

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// Sends already recorded under the stored key format must still deduplicate after an upgrade, so
// the format is pinned here: an Automation step's key names its run and its Step id (ADR 0122).
func TestAStepRequestKeepsTheStoredKeyFormat(t *testing.T) {
	stepID := automationstep.MustParseID("9c2251c9-031a-5e1e-b3a5-d4d37085ffe8")

	req := stepRequest(&ent.Automation{ID: 1}, &ent.AutomationRun{ID: 1000}, 1, outboundmessages.Kept{}, stepID, nil, &ent.Contact{ID: 9},
		outboundmessages.EmailContent{Subject: "Hi", Body: "<p>Hi</p>"}, outboundmessages.Waited{})

	assert.Equal(t, "automation:1000:9c2251c9-031a-5e1e-b3a5-d4d37085ffe8", req.Key)
}
