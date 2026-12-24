package messaging

import (
	"context"
	"errors"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// MailFrom is what an email provider says of the envelope domain (MAIL FROM, Return-Path) it sends
// a Sending domain's mail with, where SPF is checked (ADR 0184). With no custom domain, the
// requirements apply to a recommended custom setup. A Provider with none to recommend, as an
// SES-compatible service, leaves all four record fields empty.
type MailFrom struct {
	MXTarget       string
	MXPreference   uint32
	SPFInclude     string
	RecommendedTXT string
	// Domain is the custom MAIL FROM domain set at the provider; empty is none.
	Domain string
	// Status is the provider's status of Domain; empty when Domain is.
	Status providers.MailFromStatus
	// OnMXFailure is what the provider does with a send while Domain's MX record fails; empty when
	// Domain is.
	OnMXFailure providers.MXFailureBehavior
}

// HasRecords says the report names records of a custom setup, whole or not.
func (m MailFrom) HasRecords() bool {
	return m.MXTarget != "" || m.MXPreference != 0 || m.SPFInclude != "" || m.RecommendedTXT != ""
}

// MailFromReader is implemented by a sender whose provider keeps a Sending domain's envelope as a
// setting of its own. It only reads: the setting is the sender's to make
// at the provider.
type MailFromReader interface {
	// MailFrom reads the envelope the provider uses for domain. An error is no answer: no
	// permission, no identity of the domain at the provider, an answer it cannot read, a timeout.
	MailFrom(ctx context.Context, domain string) (MailFrom, error)
}

// AsMailFromReader reports the MailFromReader behind sender, looking through the metrics decorator
// Catalog.BuildEmail wraps every sender in.
func AsMailFromReader(sender EmailSender) (MailFromReader, bool) {
	return providerAs[MailFromReader](sender)
}

// ErrKeepsNoEnvelope is an account whose Provider keeps no envelope to read.
var ErrKeepsNoEnvelope = errors.New("messaging: the provider keeps no envelope")

// mailFromOf translates the executor's envelope facts into the values stored by the app.
func mailFromOf(report *integrationv1.MailFromCheck) (MailFrom, error) {
	if report == nil {
		return MailFrom{}, ErrKeepsNoEnvelope
	}
	result := MailFrom{
		Domain: report.GetDomain(), MXTarget: report.GetMxTarget(), MXPreference: report.GetMxPreference(),
		SPFInclude: report.GetSpfInclude(), RecommendedTXT: report.GetRecommendedTxt(),
	}
	if result.Domain == "" {
		return result, nil
	}
	result.Status = mailFromStatuses[report.GetStatus()]
	result.OnMXFailure = mxFailureBehaviors[report.GetMxFailureBehavior()]
	if result.Status == "" || result.OnMXFailure == "" {
		return MailFrom{}, errors.New("provider check returned unknown MAIL FROM settings")
	}
	return result, nil
}

var mailFromStatuses = map[integrationv1.MailFromStatus]providers.MailFromStatus{
	integrationv1.MailFromStatus_MAIL_FROM_STATUS_PENDING:           providers.MailFromPending,
	integrationv1.MailFromStatus_MAIL_FROM_STATUS_SUCCESS:           providers.MailFromSuccess,
	integrationv1.MailFromStatus_MAIL_FROM_STATUS_FAILED:            providers.MailFromFailed,
	integrationv1.MailFromStatus_MAIL_FROM_STATUS_TEMPORARY_FAILURE: providers.MailFromTemporaryFailure,
}

var mxFailureBehaviors = map[integrationv1.MxFailureBehavior]providers.MXFailureBehavior{
	integrationv1.MxFailureBehavior_MX_FAILURE_BEHAVIOR_FALL_BACK: providers.MXFailureFallBack,
	integrationv1.MxFailureBehavior_MX_FAILURE_BEHAVIOR_REJECT:    providers.MXFailureReject,
}
