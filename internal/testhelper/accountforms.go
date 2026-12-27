package testhelper

import (
	"context"
	"sync/atomic"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/integrationstest"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
)

// AccountFormID and AccountFormName are the one form of an AccountFormsDesk's account.
const (
	AccountFormID   = "account-form"
	AccountFormName = "Spring webinar"
)

// AccountFormsDesk is a support desk whose forms belong to the account: they are read from it, and a person's
// answer names the form. Its signed submissions are integrationstest.SupportDeskConsentSubmission's.
type AccountFormsDesk struct {
	integrationstest.HistorySupportDesk

	// Unavailable stops the reads of the account's forms.
	Unavailable atomic.Bool
	// Complete says that every form of the account was read.
	Complete atomic.Bool
}

func (d *AccountFormsDesk) Provider() providerexec.Provider {
	provider := d.HistorySupportDesk.Provider()
	provider.Manifest = d.Manifest()
	provider.Callbacks, provider.ConsentForms = d, d
	provider.ImportStreams = nil
	return provider
}

// Manifest declares forms of the account in place of the support desk's own.
func (d *AccountFormsDesk) Manifest() *v1.ProviderManifest {
	manifest := d.HistorySupportDesk.Manifest()
	manifest.DataSource.ImportStreams = nil
	manifest.DataSource.ReceiveEvents.ConsentForms = nil
	manifest.DataSource.ReceiveEvents.AccountConsentForms = true
	return manifest
}

// ListConsentForms reads the account's form.
func (d *AccountFormsDesk) ListConsentForms(context.Context, *v1.ListConsentFormsRequest) (*v1.ListConsentFormsResponse, error) {
	if d.Unavailable.Load() {
		return &v1.ListConsentFormsResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, nil
	}
	return &v1.ListConsentFormsResponse{Incomplete: !d.Complete.Load(), Forms: []*v1.ConsentForm{{
		Id: AccountFormID, DisplayName: AccountFormName,
		Questions: []*v1.ConsentQuestion{
			{Id: "news", Wording: "Send me product news"},
			{Id: "offers", Wording: "Send me offers"},
			{Id: "required", Wording: "I agree to receive updates", Required: true},
		},
	}}}, nil
}

// VerifyCallback reports a submission as one of the account's form.
func (d *AccountFormsDesk) VerifyCallback(ctx context.Context, req *v1.VerifyCallbackRequest) (*v1.VerifyCallbackResponse, error) {
	reply, err := d.HistorySupportDesk.VerifyCallback(ctx, req)
	for _, operation := range reply.GetBusinessEvents().GetOperations() {
		if submission := operation.GetTrack().GetConsentSubmission(); submission != nil {
			submission.FormId, submission.FormName = AccountFormID, AccountFormName
		}
	}
	return reply, err
}
