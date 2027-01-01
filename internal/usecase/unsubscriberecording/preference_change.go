package unsubscriberecording

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferenceactions"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// PreferenceAction is a change a recipient can make from the Preference page.
type PreferenceAction uint8

const (
	PreferenceOptOut PreferenceAction = iota + 1
	PreferenceReturn
	PreferenceRequestFreshLink
	PreferenceRequestConfirmation
	PreferenceRefuseTracking
	PreferenceGrantTracking
)

// PreferenceChange carries a Sending source for the actions that act on one, and the language of the
// page, which a message the change asks for is in.
type PreferenceChange struct {
	Action   PreferenceAction
	Source   sendingsource.Source
	Language i18n.Language
}

// PreferenceResult says whether the action was simulated. A real link request's result says
// nothing about delivery.
type PreferenceResult struct {
	Test bool
}

// ApplyPreference simulates any action on an inert link and otherwise applies it to the verified
// link's Destination.
func (u *PreferencePage) ApplyPreference(ctx context.Context, s *scoped.Scoped, link messagetoken.UnsubLink, change PreferenceChange) (PreferenceResult, error) {
	if link.Inert {
		return PreferenceResult{Test: true}, nil
	}
	var err error
	switch change.Action {
	case PreferenceOptOut:
		err = u.optOutPreference(ctx, s, link, change.Source)
	case PreferenceReturn:
		err = u.returnPreference(ctx, s, link, change.Source)
	case PreferenceRequestFreshLink, PreferenceRequestConfirmation, PreferenceGrantTracking:
		target, proof, verifyErr := u.verifyPreference(ctx, s, link)
		if verifyErr != nil {
			return PreferenceResult{}, preferenceRefusal(verifyErr)
		}
		in := preferenceactions.LinkInput{Link: link, Target: target, Proof: proof, Language: change.Language}
		if change.Action == PreferenceGrantTracking {
			err = u.actions.RecordTracking(ctx, s, in, true)
			break
		}
		if liveErr := workspaces.NewErasures().RequirePreferenceWorkspace(ctx, s); liveErr != nil {
			return PreferenceResult{}, preferenceRefusal(liveErr)
		}
		err = u.actions.Request(ctx, s, in, change.Action == PreferenceRequestConfirmation)
	case PreferenceRefuseTracking:
		err = u.actions.RecordTracking(ctx, s, preferenceactions.LinkInput{Target: link.Target()}, false)
	default:
		err = fmt.Errorf("unknown preference action %d", change.Action)
	}
	return PreferenceResult{}, preferenceRefusal(err)
}
