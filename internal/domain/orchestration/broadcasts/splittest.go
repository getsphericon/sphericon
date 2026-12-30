package broadcasts

// A Broadcast with more than one Variant is a Split test (ADR 0152): a test share of its audience is
// split evenly over the Variants, and the rest waits until the Winner is picked. A recipient of the
// waiting rest has no Variant and no place in the backlog; picking the Winner gives it both.

import (
	"errors"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/splitsettings"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/broadcastsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

var (
	// ErrNoSplitTest: the Broadcast has no Split test whose Winner can be picked now (winnerpick.Test):
	// it has one Variant, or its test share is not going out or gone.
	ErrNoSplitTest = validation.Conflict("broadcasts: the broadcast has no split test to pick a winner of", i18n.ErrorsBroadcastNoSplitTest)
	// ErrWinnerPicked: the Split test has its Winner, and a pick is final.
	ErrWinnerPicked = validation.Conflict("broadcasts: the winner of the split test is already picked", i18n.ErrorsBroadcastWinnerPicked)
	// ErrWinnerVariantNotFound refuses a pick of a Variant the Broadcast does not have.
	ErrWinnerVariantNotFound = validation.RefuseField(fieldname.VariantID, "broadcasts: the broadcast has no such variant", i18n.ErrorsBroadcastVariantNotFound)
	// ErrSplitTestLocalTime: a Split test sends its test share and then its rest, which a Local-time
	// schedule cannot do.
	ErrSplitTestLocalTime = validation.Conflict("broadcasts: a split test cannot be scheduled by a local time", i18n.ErrorsBroadcastSplitTestLocalTime)
	// ErrSplitTestSettings: a Split test is armed only with its test share, Winner metric and test
	// duration set.
	ErrSplitTestSettings = validation.Refuse("broadcasts: the split test settings are not set", i18n.ErrorsBroadcastSplitTestSettings)
	// ErrSplitTestLinkTracking: a Variant's clicks can be counted only over tracked links, so an SMS
	// Split test takes none whose link tracking is off.
	ErrSplitTestLinkTracking = validation.RefuseField(variantField(fieldname.LinkTracking), "broadcasts: a split test needs link tracking on every variant", i18n.ErrorsBroadcastSplitTestLinkTracking)
)

// creditedToVariant selects the Orders credited to a click of a message sent to a recipient of the
// Variant.
func creditedToVariant(workspaceID, variantID int64) predicate.Order {
	rec := sql.Table(broadcastrecipient.Table).As("variant_recipient")
	ids := sql.Select(rec.C(broadcastrecipient.FieldID)).From(rec).Where(sql.And(
		sql.EQ(rec.C(broadcastrecipient.FieldWorkspaceID), workspaceID),
		sql.EQ(rec.C(broadcastrecipient.FieldVariantID), variantID),
	))
	return outboundmessages.CreditedToRecipients(workspaceID, ids)
}

// isSplitTest reports whether b, loaded with its Variants, is a Split test.
func isSplitTest(b *ent.Broadcast) bool { return len(b.Edges.Variants) > 1 }

// WinnerOf is the Variant picked as the Winner among those of a Broadcast, nil while none is.
func WinnerOf(variants []*ent.BroadcastVariant) *ent.BroadcastVariant {
	w, _ := lo.Find(variants, func(v *ent.BroadcastVariant) bool { return v.WonAt != nil })
	return w
}

// waitingRest is the recipients of a Split test that wait for its Winner.
func waitingRest() predicate.BroadcastRecipient {
	return broadcastrecipient.And(broadcastrecipient.InTest(false), broadcastrecipient.VariantIDIsNil())
}

// notWaiting narrows the recipients of b to those that are not waiting for a Winner: every one of a
// Broadcast that was never a Split test.
func notWaiting(b *ent.Broadcast) []predicate.BroadcastRecipient {
	if b.TestShare == nil {
		return nil
	}
	return []predicate.BroadcastRecipient{broadcastrecipient.Not(waitingRest())}
}

// SplitSettingsPatch is an edit of a Split test's settings.
type SplitSettingsPatch = splitsettings.Patch

// settingsOf are the settings b stores.
func settingsOf(b *ent.Broadcast) splitsettings.Settings {
	return splitsettings.Settings{TestShare: b.TestShare, WinnerMetric: b.WinnerMetric, TestDuration: b.TestDuration}
}

// editedSplit is the settings a write leaves a Broadcast of the given number of Variants with, refused
// when one is out of the contract's range.
func editedSplit(p SplitSettingsPatch, stored splitsettings.Settings, variants int) (splitsettings.Settings, error) {
	s := p.Over(stored).Filled(variants)
	return s, checkSplit(s)
}

// checkSplit refuses a setting that is set out of the contract's range.
func checkSplit(s splitsettings.Settings) error {
	var refusals []error
	if s.TestShare != nil {
		refusals = append(refusals, validation.Range(fieldname.TestShare, *s.TestShare, broadcastsbounds.SplitTestShareMin, broadcastsbounds.SplitTestShareMax))
	}
	if s.TestDuration != nil {
		refusals = append(refusals, validation.Range(fieldname.TestDuration, *s.TestDuration, broadcastsbounds.SplitTestHoursMin, broadcastsbounds.SplitTestHoursMax))
	}
	return errors.Join(refusals...)
}

// requireSplitTest is what arming asks of a Split test beyond what it asks of any Broadcast: its
// settings, no Local-time schedule, and on SMS tracked links on every Variant (ADR 0152).
func requireSplitTest(b *ent.Broadcast) error {
	if !isSplitTest(b) {
		return nil
	}
	if b.LocalDate != nil {
		return ErrSplitTestLocalTime
	}
	s := settingsOf(b)
	if s.TestShare == nil || s.WinnerMetric == nil || s.TestDuration == nil {
		return ErrSplitTestSettings
	}
	if err := checkSplit(s); err != nil {
		return err
	}
	switch b.Channel {
	case channels.SMS:
		for i, v := range b.Edges.Variants {
			if !v.LinkTracking {
				return ErrSplitTestLinkTracking.On(validation.Nested(variantAtIndex(i), fieldname.LinkTracking))
			}
		}
	case channels.Email, channels.Telegram, channels.WhatsApp:
		// Their clicks are counted without the Variant's own setting.
	}
	return nil
}
