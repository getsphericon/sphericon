package messaging_test

import (
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

func TestATelegramRefusalReadsAsItsDiagnosticCode(t *testing.T) {
	for diagnostic, want := range map[integrationv1.Diagnostic]string{
		integrationv1.Diagnostic_DIAGNOSTIC_BOT_BLOCKED:          "bot_blocked",
		integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE: "executor_unavailable",
		integrationv1.Diagnostic_DIAGNOSTIC_UNSPECIFIED:          "provider_refused",
		integrationv1.Diagnostic(10_000):                         "provider_refused",
	} {
		err := &messaging.TelegramError{Code: 400, Diagnostic: diagnostic}
		assert.Equal(t, want, err.Reason(), "%v", diagnostic)
	}
}
