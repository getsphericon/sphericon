package outboundmessages

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// UnverifiedFromError is the refusal to arm an email send whose From is on no verified Sending
// domain (ADR 0233). It carries the From, so each surface refuses in its own words: a Broadcast on
// its From field, an Automation's Publish with a problem code of its own.
type UnverifiedFromError struct {
	// Address is the From the send would go out as: its own, else its Integration's.
	Address string
	// SendingDomain is the domain of the From, the one a person has to verify.
	SendingDomain string
	// Integration is the name of the Integration the send goes through: the one named, else its
	// Channel's default.
	Integration string
}

func (e *UnverifiedFromError) Error() string {
	return fmt.Sprintf("outbound: the from %s is on no verified sending domain", e.Address)
}

// RequireVerifiedFrom refuses to arm a send of content through the Integration integrationID (nil:
// its Channel's default) while its From is on no verified Sending domain (*UnverifiedFromError,
// ADR 0233). It asks the send's own gate without sending (the module's preflight) and keeps only
// holdreason.UnverifiedDomain, so the start and the send cannot drift: every other hold is the
// send's own to wait out, or an arming check's beside this one (RequirePostalAddress, Armable). A
// sender that keeps its mail inside (a Test inbox) has no such hold, and a send that started from
// a verified domain that then lost it is still held at send time.
func (m *Module) RequireVerifiedFrom(ctx context.Context, s *ent.Scoped, content Content, integrationID *int64) error {
	ws, err := m.workspace(ctx, s)
	if err != nil {
		return err
	}
	g, err := m.preflight(ctx, s, ws, PreflightInput{Content: content, IntegrationID: integrationID})
	if err != nil || g.hold != holdreason.UnverifiedDomain {
		return err
	}
	return &UnverifiedFromError{Address: g.as.address.String(), SendingDomain: g.as.sendingDomain, Integration: g.route.Integration.Name}
}
