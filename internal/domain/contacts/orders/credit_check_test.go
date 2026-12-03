package orders_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The database refuses an Order credited to both a Broadcast and an Automation, or credited without
// the click time and the clicked message, or with either and no credit, whatever code writes it
// (orders_credit_check), an Automation's credit without the clicked message's version and Step id,
// one without the other, either on a credit that is no Automation's, or the clicked message's send
// time without a credit (orders_credited_send_check, ADR 0191), and a currency that is no ISO 4217 code in
// capitals (orders_currency_format).
// clickedStep is a Step id; the CHECK reads only whether it is set.
const clickedStep = automationstep.ID("0245f8a8-d748-5892-a036-75c8761fefa4")

func TestTheDatabaseRefusesABrokenCredit(t *testing.T) {
	cases := map[string]func(c *ent.OrderScopedCreate){
		"both credited": func(c *ent.OrderScopedCreate) {
			c.SetBroadcastID(fixtures.BroadcastSentID).SetAutomationID(fixtures.AutomationWelcomeSeriesID).
				SetCreditedClickAt(time.Now()).SetCreditedMessageID(fixtures.OutboundMessageTrackingSampleID)
		},
		"credited without a click": func(c *ent.OrderScopedCreate) {
			c.SetBroadcastID(fixtures.BroadcastSentID).SetCreditedMessageID(fixtures.OutboundMessageTrackingSampleID)
		},
		"credited without a message": func(c *ent.OrderScopedCreate) {
			c.SetBroadcastID(fixtures.BroadcastSentID).SetCreditedClickAt(time.Now())
		},
		"a click without a credit": func(c *ent.OrderScopedCreate) {
			c.SetCreditedClickAt(time.Now()).SetCreditedMessageID(fixtures.OutboundMessageTrackingSampleID)
		},
		"a message without a credit": func(c *ent.OrderScopedCreate) {
			c.SetCreditedMessageID(fixtures.OutboundMessageTrackingSampleID)
		},
		"an Automation's credit without its version and Step": func(c *ent.OrderScopedCreate) {
			c.SetAutomationID(fixtures.AutomationWelcomeSeriesID).SetCreditedClickAt(time.Now()).
				SetCreditedMessageID(fixtures.OutboundMessageTrackingSampleID)
		},
		"a version without its Step": func(c *ent.OrderScopedCreate) {
			c.SetAutomationID(fixtures.AutomationWelcomeSeriesID).SetCreditedClickAt(time.Now()).
				SetCreditedMessageID(fixtures.OutboundMessageTrackingSampleID).
				SetCreditedVersionID(fixtures.AutomationWelcomeSeriesVersionID)
		},
		"a Step without its version": func(c *ent.OrderScopedCreate) {
			c.SetAutomationID(fixtures.AutomationWelcomeSeriesID).SetCreditedClickAt(time.Now()).
				SetCreditedMessageID(fixtures.OutboundMessageTrackingSampleID).SetCreditedStepID(clickedStep)
		},
		"a Step on a Broadcast's credit": func(c *ent.OrderScopedCreate) {
			c.SetBroadcastID(fixtures.BroadcastSentID).SetCreditedClickAt(time.Now()).
				SetCreditedMessageID(fixtures.OutboundMessageTrackingSampleID).
				SetCreditedVersionID(fixtures.AutomationWelcomeSeriesVersionID).SetCreditedStepID(clickedStep)
		},
		"a Step with no credit": func(c *ent.OrderScopedCreate) {
			c.SetCreditedVersionID(fixtures.AutomationWelcomeSeriesVersionID).SetCreditedStepID(clickedStep)
		},
		"a send time with no credit": func(c *ent.OrderScopedCreate) {
			c.SetCreditedSentAt(time.Now())
		},
		"a lower-case currency": func(c *ent.OrderScopedCreate) { c.SetCurrency("usd") },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			// test writes: the refused insert is the operation under test.
			create := env.DB.Scoped(fixtures.AcmeID).Order().Create().SetOrderID("broken").SetCurrency("USD")
			change(create)
			err := create.Exec(t.Context())
			require.Error(t, err)
			assert.True(t, ent.IsConstraintError(err), "a constraint refuses it: %v", err)
		})
	}
}
