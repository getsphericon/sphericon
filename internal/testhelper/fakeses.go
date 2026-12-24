package testhelper

import (
	"strings"
	"sync"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// FakeSES stands in for the SES account behind every Integration whose Connection is an SES one: its send quota, whether it has an Integration's configuration set and the
// custom MAIL FROM of each Sending domain's identity are whatever the test scripts (by default
// none is reported, the set exists, no identity has a custom MAIL FROM and every lookup
// succeeds), so no test ever reaches the real SES API.
type FakeSES struct {
	mu          sync.Mutex
	quota       messaging.Quota
	quotaUntold bool
	err         error
	setMissing  bool
	setErr      error
	mailFrom    map[string]messaging.MailFrom
	mailFromErr error
	noRecords   bool
	onCheck     func()
}

// OnAccountCheck runs fn while the next connection check of an account waits for its answer (nil
// clears it): what another writer does while SES is slow.
func (f *FakeSES) OnAccountCheck(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.onCheck = fn
}

// SetQuota makes the next GetSendQuota calls report quota (and succeed).
func (f *FakeSES) SetQuota(quota messaging.Quota) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.quota, f.quotaUntold, f.err = quota, false, nil
}

// SetQuotaUntold makes the next GetSendQuota calls succeed with no quota, as an SES-compatible
// service without the account call answers.
func (f *FakeSES) SetQuotaUntold() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.quotaUntold, f.err = true, nil
}

// SetNoMailFromRecords makes the next GetEmailIdentity calls recommend no records, as for an
// SES-compatible service, whose records are not Amazon's.
func (f *FakeSES) SetNoMailFromRecords() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.noRecords = true
}

// SetQuotaErr makes the next GetSendQuota calls fail with err (nil clears it): a
// missing ses:GetSendQuota permission, or a timeout.
func (f *FakeSES) SetQuotaErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// SetConfigurationSetMissing makes the next GetConfigurationSet calls answer that the account has
// no such set (true) or has it (false), and succeed.
func (f *FakeSES) SetConfigurationSetMissing(missing bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.setMissing, f.setErr = missing, nil
}

// SetConfigurationSetErr makes the next GetConfigurationSet calls fail with err (nil clears it):
// a missing ses:GetConfigurationSet permission, or an SES-compatible service without the call.
func (f *FakeSES) SetConfigurationSetErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.setErr = err
}

// SetMailFrom makes the next GetEmailIdentity calls for domain answer mailFrom (the zero MailFrom
// is no custom MAIL FROM), and every read succeed.
func (f *FakeSES) SetMailFrom(domain string, mailFrom messaging.MailFrom) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.mailFrom == nil {
		f.mailFrom = map[string]messaging.MailFrom{}
	}
	f.mailFrom[domain], f.mailFromErr = mailFrom, nil
}

// SetMailFromErr makes the next GetEmailIdentity calls fail with err (nil clears it): a missing
// ses:GetEmailIdentity permission, or a read that timed out.
func (f *FakeSES) SetMailFromErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mailFromErr = err
}

// Check answers the connection check of an SES account from what the test scripted: the send
// quota, whether the set a sender names exists and the custom MAIL FROM of the domain asked for.
func (f *FakeSES) Check(req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	f.mu.Lock()
	during := f.onCheck
	if req.GetEmailDomain() == "" && len(req.GetUseSettings()) == 0 {
		f.onCheck = nil
	} else {
		during = nil
	}
	f.mu.Unlock()
	if during != nil {
		during()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	out := &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}
	switch {
	case req.GetEmailDomain() != "":
		if f.mailFromErr != nil {
			return nil, f.mailFromErr
		}
		m := f.mailFrom[req.GetEmailDomain()]
		out.MailFrom = &integrationv1.MailFromCheck{Domain: m.Domain}
		if !f.noRecords {
			out.MailFrom.MxTarget, out.MailFrom.MxPreference = "feedback-smtp.eu-west-1.amazonses.com", 10
			out.MailFrom.SpfInclude, out.MailFrom.RecommendedTxt = "amazonses.com", "v=spf1 include:amazonses.com ~all"
		}
		if m.Domain != "" {
			out.MailFrom.Status = map[providers.MailFromStatus]integrationv1.MailFromStatus{
				providers.MailFromPending:          integrationv1.MailFromStatus_MAIL_FROM_STATUS_PENDING,
				providers.MailFromSuccess:          integrationv1.MailFromStatus_MAIL_FROM_STATUS_SUCCESS,
				providers.MailFromFailed:           integrationv1.MailFromStatus_MAIL_FROM_STATUS_FAILED,
				providers.MailFromTemporaryFailure: integrationv1.MailFromStatus_MAIL_FROM_STATUS_TEMPORARY_FAILURE,
			}[m.Status]
			out.MailFrom.MxFailureBehavior = map[providers.MXFailureBehavior]integrationv1.MxFailureBehavior{
				providers.MXFailureFallBack: integrationv1.MxFailureBehavior_MX_FAILURE_BEHAVIOR_FALL_BACK,
				providers.MXFailureReject:   integrationv1.MxFailureBehavior_MX_FAILURE_BEHAVIOR_REJECT,
			}[m.OnMXFailure]
		}
	case len(req.GetUseSettings()) > 0:
		if f.setErr != nil {
			return nil, f.setErr
		}
		if f.setMissing {
			out.Warnings = []*integrationv1.CheckWarning{{
				Code: integrationv1.CheckWarningCode_CHECK_WARNING_CODE_SETTING_NOT_FOUND, Property: "configurationSet",
			}}
		}
	default:
		if f.err != nil {
			return nil, f.err
		}
		if f.quotaUntold {
			return out, nil
		}
		out.SendQuota = &integrationv1.SendQuota{Sandbox: f.quota.Sandbox}
		if f.quota.PerSecond != nil {
			out.SendQuota.PerSecond = new(int64(*f.quota.PerSecond))
		}
		if f.quota.PerDay != nil {
			out.SendQuota.PerDay = new(int64(*f.quota.PerDay))
		}
		out.SendQuota.Enforcement = strings.ToUpper(string(f.quota.Enforcement))
	}
	return out, nil
}
