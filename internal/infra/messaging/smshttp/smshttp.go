// Package smshttp sends SMS through a Workspace's HTTPS translator (ADR 0289).
package smshttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smstranslator"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/smshttpbounds"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Config is sealed on the Integration. The account and secret are the HTTP Basic credentials.
type Config struct {
	Endpoint  string `json:"endpoint"`
	AccountID string `json:"account_id"`
	Secret    string `json:"secret"`
	From      string `json:"from"`
}

var (
	ErrEndpoint = errors.New("the SMS translator endpoint must be an HTTPS URL without user information or a fragment")
	ErrAccount  = errors.New("the SMS account id must be non-empty and cannot contain a colon")
	ErrFrom     = errors.New("the SMS sender is required")
	ErrSecret   = errors.New("the SMS secret key is required")
)

var accountIDPattern = regexp.MustCompile(smshttpbounds.AccountIdPattern)

func Validate(c Config) error {
	endpoint, err := url.Parse(c.Endpoint)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" || endpoint.User != nil || strings.Contains(c.Endpoint, "#") {
		return ErrEndpoint
	}
	if len(c.AccountID) < smshttpbounds.AccountIdMinLength || !accountIDPattern.MatchString(c.AccountID) {
		return ErrAccount
	}
	if len(c.From) < smshttpbounds.SenderMinLength {
		return ErrFrom
	}
	if c.Secret == "" {
		return ErrSecret
	}
	return nil
}

func parse(raw []byte) (Config, error) {
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return Config{}, err
	}
	return c, Validate(c)
}

// Descriptor registers SMS over HTTP with the catalog using the guarded outbound client.
func Descriptor(client webhook.Doer) messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: providers.SMSHTTP,
		Validate: func(raw []byte) error {
			_, err := parse(raw)
			return err
		},
		Build: func(raw []byte, _ messaging.Deps) (any, error) {
			cfg, err := parse(raw)
			if err != nil {
				return nil, err
			}
			return sender{cfg: cfg, client: client}, nil
		},
	}
}

type sender struct {
	cfg    Config
	client webhook.Doer
}

const maxAnswerBytes = 64 << 10

func (s sender) Send(ctx context.Context, msg messaging.SMSMessage) (messaging.SMSSent, error) {
	payload := smstranslator.SmsTranslatorRequest{
		Sender: smstranslator.SmsHttpSender(s.cfg.From), Destination: msg.To, Text: msg.Body,
	}
	payload.OutboundMessageId.SetToNull()
	payload.ReportUrl.SetToNull()
	payload.LatestDeliveryAt.SetToNull()
	if msg.LatestDeliveryAt != nil {
		payload.LatestDeliveryAt.SetTo(smstranslator.Timestamp(*msg.LatestDeliveryAt))
	}
	if msg.OutboundMessageID != 0 {
		payload.OutboundMessageId.SetTo(convert.ID[smstranslator.EntityId](msg.OutboundMessageID))
	}
	if msg.StatusCallback != "" {
		report, err := url.Parse(msg.StatusCallback)
		if err != nil {
			return messaging.SMSSent{}, err
		}
		payload.ReportUrl.SetTo(*report)
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return messaging.SMSSent{}, err
	}
	var started atomic.Bool
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		WroteHeaders: func() { started.Store(true) },
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.Endpoint, bytes.NewReader(body))
	if err != nil {
		return messaging.SMSSent{}, messaging.ErrSMSUnavailable
	}
	req.SetBasicAuth(s.cfg.AccountID, s.cfg.Secret)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set(apiversion.Header, string(apiversion.Current))
	res, err := s.client.Do(req)
	if err != nil {
		if started.Load() {
			return messaging.SMSSent{}, messaging.ErrAmbiguous
		}
		return messaging.SMSSent{}, messaging.ErrSMSUnavailable
	}
	defer func() { _ = res.Body.Close() }()
	body, err = io.ReadAll(io.LimitReader(res.Body, maxAnswerBytes+1))
	if err != nil || len(body) > maxAnswerBytes {
		return messaging.SMSSent{}, messaging.ErrAmbiguous
	}
	var response smstranslator.SmsTranslatorAnswer
	if err := json.Unmarshal(body, &response); err != nil {
		return messaging.SMSSent{}, messaging.ErrAmbiguous
	}
	return result(response.OneOf, res.StatusCode)
}

func result(answer smstranslator.SmsTranslatorAnswerSum, status int) (messaging.SMSSent, error) {
	success := status >= 200 && status < 300
	if accepted, ok := answer.GetSmsTranslatorAccepted(); ok && success {
		id := string(accepted.ProviderMessageId)
		if len(strings.TrimSpace(id)) >= smshttpbounds.SmsTranslatorProviderIdMinLength && len(id) <= smshttpbounds.SmsTranslatorProviderIdMaxLength {
			return messaging.SMSSent{ID: id}, nil
		}
	}
	if refused, ok := answer.GetSmsTranslatorRefused(); ok && (success || status >= 400 && status < 600) && refused.Reason != "" {
		return messaging.SMSSent{}, &messaging.SMSError{
			Status: status, ProviderCode: refused.Code, Message: refused.Explanation,
			Refusal: messaging.NormalizeSMSRefusal(messaging.SMSRefusal(refused.Reason)),
		}
	}
	return messaging.SMSSent{}, messaging.ErrAmbiguous
}
