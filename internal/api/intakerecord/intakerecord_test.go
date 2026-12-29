package intakerecord_test

import (
	"errors"
	"testing"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/api/intakerecord"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func TestSettleDecidesTheOutcomeAndReasonOfAnItem(t *testing.T) {
	for name, tc := range map[string]struct {
		item    trackingintake.Item
		refused bool
		err     error
		want    trackingattempts.Result
	}{
		"taken": {
			item: trackingintake.Item{ContactID: 7},
			want: trackingattempts.Result{Outcome: trackingattempts.OutcomeAccepted, ContactID: 7},
		},
		"taken with a warning": {
			item: trackingintake.Item{Note: "stored without its locale"},
			want: trackingattempts.Result{Outcome: trackingattempts.OutcomeAccepted, Reason: "stored without its locale"},
		},
		"a duplicate": {
			item: trackingintake.Item{Duplicate: true},
			want: trackingattempts.Result{Outcome: trackingattempts.OutcomeDuplicate},
		},
		"an item the batch refused, with why": {
			item: trackingintake.Item{RefusedReason: "the action is reserved"}, refused: true,
			want: trackingattempts.Result{Outcome: trackingattempts.OutcomeRejected, Reason: "the action is reserved"},
		},
		"an item the batch refused, with nothing said": {
			refused: true,
			want:    trackingattempts.Result{Outcome: trackingattempts.OutcomeRejected, Reason: "Tracking item failed"},
		},
		"a refusal of the call": {
			err: validation.ErrUnknownAPIVersion,
			want: trackingattempts.Result{Outcome: trackingattempts.OutcomeRejected, Reason: "the API does not serve this version: the Sphericon-Version header names one it does not have, " +
				"or the credential pins one that was retired; send a version the contract lists, or create a new credential"},
		},
		"a failure of the call": {
			err:  errors.New("the database is gone"),
			want: trackingattempts.Result{Outcome: trackingattempts.OutcomeRejected, Reason: "Tracking request failed"},
		},
		"an item committed before the call failed": {
			item: trackingintake.Item{Committed: true}, err: errors.New("the database is gone"),
			want: trackingattempts.Result{Outcome: trackingattempts.OutcomeAccepted},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := intakerecord.Settle(tc.item, tc.refused, tc.err)

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestUndecodedReasonSaysWhyABodyWasNotDecoded(t *testing.T) {
	failed := &ogenerrors.DecodeRequestError{Err: errors.New("invalid")}
	for name, tc := range map[string]struct {
		raw, detail, want string
	}{
		"a body that is no JSON":            {`{"events":`, "unexpected EOF", "Could not decode the tracking request"},
		"a body that was not read":          {``, "request body required", "Could not decode the tracking request"},
		"JSON that fails the contract":      {`{"events":[]}`, "events: too short", "events: too short"},
		"JSON whose problem has no details": {`[]`, "", "Could not decode the tracking request"},
	} {
		t.Run(name, func(t *testing.T) {
			got := intakerecord.UndecodedReason(t.Context(), []byte(tc.raw), failed, tc.detail)

			assert.Equal(t, tc.want, got)
		})
	}
}
