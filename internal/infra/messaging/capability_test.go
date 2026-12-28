package messaging_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// silentSender says nothing of where it delivers: the generated mock has no DeliversOutside.
func silentSender() *EmailSenderMock {
	return &EmailSenderMock{SendFunc: func(context.Context, messaging.EmailMessage) (messaging.Receipt, error) {
		return messaging.Receipt{}, nil
	}}
}

// keepingSender is a sender whose provider keeps what it is sent inside.
func keepingSender() *OutsideDeliveringSenderMock {
	return &OutsideDeliveringSenderMock{
		SendFunc: func(context.Context, messaging.EmailMessage) (messaging.Receipt, error) {
			return messaging.Receipt{}, nil
		},
		DeliversOutsideFunc: func() bool { return false },
	}
}

// A sender says whether it delivers outside; one that says nothing does, and the answer
// survives the metrics decorator every email sender is built in.
func TestDeliversOutsideIsReadThroughTheMetricsDecorator(t *testing.T) {
	silent := resolved(t, providers.ID("smtp"), silentSender())
	kept := resolved(t, providers.ID("ses"), keepingSender())

	assert.True(t, messaging.DeliversOutside(silent), "a sender that says nothing delivers outside")
	assert.False(t, messaging.DeliversOutside(kept))
}
