// Package systemmail builds sphericon's own (platform) email sender: the one that mails Users
// and Workspace owners on the Instance's behalf (verification, resets, notices), as opposed to a
// Workspace's sender. It is configured by the self-hoster, not by a tenant.
package systemmail

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"

	shared "github.com/getsphericon/integrations/providers/ses"
	transport "github.com/getsphericon/integrations/providers/smtp"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// defaultFromName is the display name of system mail when SPHERICON_SYSTEM_EMAIL_FROM_NAME is unset.
const defaultFromName = "sphericon"

// Sender builds the system sender from config through the catalog: "ses" is SES, any other
// provider name the SMTP relay (mailpit in development). The From address is
// SPHERICON_SYSTEM_EMAIL_FROM. Same abstraction as a
// Workspace's sends, just the Instance's own provider; it is never signed with a Workspace's
// Sending domain. An Instance with no outbound mail (config.Config.SystemMailConfigured) has no
// system sender: Sender returns nil, and every consumer reads nil as "no outbound mail" (ADR 0041).
func Sender(cfg *config.Config, catalog *messaging.Catalog) (messaging.EmailSender, error) {
	if !cfg.SystemMailConfigured() {
		return nil, nil
	}
	from := cfg.SystemEmailFrom
	fromName := cmp.Or(cfg.SystemEmailFromName, defaultFromName)
	replyTo := cfg.SystemEmailReplyTo
	if replyTo != "" {
		address, err := emailaddress.Parse(replyTo)
		if err != nil {
			return nil, fmt.Errorf("systemmail: SPHERICON_SYSTEM_EMAIL_REPLY_TO must be one bare address: %w: %w", messaging.ErrSenderConfiguration, err)
		}
		replyTo = address.String()
	}
	inner, err := buildProvider(cfg, catalog, from, fromName)
	if err != nil {
		return nil, err
	}
	return replyToSender{EmailSender: inner, replyTo: replyTo}, nil
}

// replyToSender sets the System sender's own Reply-To on a message that names none. The System
// sender is not an Integration, so the Reply-To is not in a provider config (ADR 0257).
type replyToSender struct {
	messaging.EmailSender

	replyTo string
}

func (s replyToSender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	msg.ReplyTo = cmp.Or(msg.ReplyTo, s.replyTo)
	return s.EmailSender.Send(ctx, msg)
}

// DefaultFrom forwards the provider's default From, which the embedding would hide.
func (s replyToSender) DefaultFrom() (address emailaddress.Address, name string) {
	if d, ok := s.EmailSender.(messaging.DefaultFromer); ok {
		return d.DefaultFrom()
	}
	return "", ""
}

var _ messaging.DefaultFromer = replyToSender{}

func buildProvider(cfg *config.Config, catalog *messaging.Catalog, from, fromName string) (messaging.EmailSender, error) {
	if cfg.SystemMailViaSES() {
		blob, err := json.Marshal(map[string]any{
			"region":          cfg.SESRegion,
			"accessKeyId":     cfg.SESAccessKeyID,
			"secretAccessKey": cfg.SESSecretAccessKey,
			"from":            from,
			"fromName":        fromName,
		})
		if err != nil {
			return nil, err
		}
		return catalog.BuildEmail(shared.ID, blob, messaging.Deps{})
	}
	blob, err := json.Marshal(map[string]any{
		"host":     cfg.SMTPHost,
		"port":     cfg.SMTPPort,
		"username": cfg.SMTPUser,
		"password": cfg.SMTPPass,
		"from":     from,
		"fromName": fromName,
	})
	if err != nil {
		return nil, err
	}
	return catalog.BuildEmail(transport.ID, blob, messaging.Deps{})
}
