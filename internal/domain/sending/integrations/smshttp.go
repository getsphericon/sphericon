package integrations

import (
	"encoding/json"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smshttp"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// RedactedSMSHTTP is the read side of SMS over HTTP. It holds no Basic authentication secret.
type RedactedSMSHTTP struct {
	Endpoint  string
	AccountID string
	From      string
}

func redactSMSHTTP(plaintext []byte) (RedactedConfig, error) {
	var c smshttp.Config
	if err := json.Unmarshal(plaintext, &c); err != nil {
		return RedactedConfig{}, err
	}
	return RedactedConfig{SMSHTTP: &RedactedSMSHTTP{Endpoint: c.Endpoint, AccountID: c.AccountID, From: c.From}}, nil
}

func mergeSMSHTTP(next, prev []byte) ([]byte, error) {
	var n smshttp.Config
	if err := json.Unmarshal(next, &n); err != nil {
		return nil, err
	}
	if n.Secret != "" {
		return next, nil
	}
	var p smshttp.Config
	if err := json.Unmarshal(prev, &p); err != nil {
		return nil, err
	}
	if n.Endpoint != p.Endpoint {
		return nil, refuse(validation.Nested(fieldname.Config, fieldname.Secret), i18n.ErrorsIntegrationSmsHttpSecretRequired, nil)
	}
	n.Secret = p.Secret
	return json.Marshal(n)
}

func validateSMSHTTP(c smshttp.Config) error {
	err := smshttp.Validate(c)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, smshttp.ErrEndpoint):
		return refuse(validation.Nested(fieldname.Config, fieldname.Endpoint), i18n.ErrorsIntegrationSmsHttpEndpoint, nil)
	case errors.Is(err, smshttp.ErrAccount):
		return refuse(validation.Nested(fieldname.Config, fieldname.AccountID), i18n.ErrorsIntegrationSmsHttpAccount, nil)
	case errors.Is(err, smshttp.ErrFrom):
		return refuse(validation.Nested(fieldname.Config, fieldname.From), i18n.ErrorsIntegrationFieldRequired, nil)
	case errors.Is(err, smshttp.ErrSecret):
		return refuse(validation.Nested(fieldname.Config, fieldname.Secret), i18n.ErrorsIntegrationFieldRequired, nil)
	default:
		return err
	}
}

// SMSHandOver describes the capabilities that affect an SMS send.
type SMSHandOver struct {
	DeliveryDeadline bool
	NeedsUnsubscribe bool
}

// SMSHandOverOf resolves the policy from the Integration even while its account holds sends.
func (m *Module) SMSHandOverOf(row *ent.Integration) (SMSHandOver, error) {
	if row == nil || row.Provider != providers.SMSHTTP {
		return SMSHandOver{}, nil
	}
	settings, err := m.InboundSettings(row)
	if err != nil {
		return SMSHandOver{}, err
	}
	generic, _ := settings.(inbound.GenericSettings)
	return SMSHandOver{DeliveryDeadline: true, NeedsUnsubscribe: !generic.ReceivesReplies}, nil
}
