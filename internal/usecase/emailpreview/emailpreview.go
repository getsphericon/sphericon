// Package emailpreview renders the Preview of a message's content on email as a send shows it (ADR 0256).
package emailpreview

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// UseCase renders an unsaved email for its editor's Preview: the content a save would store, in the
// Brand kit's style when it names none, shown as a marketing send renders it. It writes nothing.
type UseCase struct {
	brandKits *brandkits.Module
	outbound  *outboundmessages.Module
}

// New builds the Preview over the Brand kit that gives the content its body and the Outbound send
// module that shows it as the send renders it.
func New(kits *brandkits.Module, outbound *outboundmessages.Module) *UseCase {
	return &UseCase{brandKits: kits, outbound: outbound}
}

// Run is the final HTML of the content as a send of a Broadcast renders it with the sample data of a
// Test send: the footer and its fallback lines, the wrapped links and the pixel, every token inert
// (ADR 0256). A document or style the Email blocks refuse is the save's refusal.
func (u *UseCase) Run(ctx context.Context, s *ent.Scoped, in brandkits.PreviewInput) (string, error) {
	body, err := u.brandKits.Preview(ctx, s, in)
	if err != nil {
		return "", err
	}
	shown, err := u.outbound.RenderForShow(ctx, s, outboundmessages.EmailContent{Body: body}, "")
	if err != nil {
		return "", err
	}
	return shown.HTML, nil
}
