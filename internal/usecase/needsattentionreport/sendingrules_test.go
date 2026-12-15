package needsattentionreport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// A wait for the Sending window or the Frequency cap, and a send either Skipped, are a normal
// effect of the sending rules, not trouble (ADR 0178): the Patient Workspace has a Recipient of its
// sending Broadcast waiting for its window, an Enrollment waiting at its email Step for the cap, and
// a message Skipped for the cap, and its report lists its two configuration items alone.
func TestTheSendingRulesWaitsAndSkipsNeedNoAttention(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.PatientID)

	assert.Equal(t, []needsattentionreport.Kind{needsattentionreport.KindAutomationCannotSend, needsattentionreport.KindIntegrationNoInboundAdapter}, kinds(items))
}
