package providercatalog

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// ConsentFormList are the forms of an account whose questions can record a person's consent.
type ConsentFormList struct {
	Forms []*integrationv1.ConsentForm
	// Incomplete says the account has more forms than were read.
	Incomplete bool
}

// Validate accepts questions the forms have. One that is missing from a list cut short may exist still.
func (l ConsentFormList) Validate(picks map[string]string) error {
	err := ValidateConsentQuestions(&integrationv1.EventReception{ConsentForms: l.Forms}, picks)
	if err != nil && l.Incomplete {
		return errCatalogUnavailable
	}
	return err
}

// RequireAccountConsentForms refuses a Data source without an account whose forms can be read.
func RequireAccountConsentForms(definition *integrationv1.DataSourceDefinition, accountFree bool) error {
	if accountFree || !definition.GetReceiveEvents().GetAccountConsentForms() {
		return ErrSetupUnsupported
	}
	return nil
}

// ConsentForms reads them from the service.
func (m *Module) ConsentForms(ctx context.Context, request *integrationv1.ListConsentFormsRequest) (ConsentFormList, error) {
	lister, ok := m.executor.(providerexec.ConsentFormLister)
	if !ok {
		return ConsentFormList{}, ErrSetupUnsupported
	}
	reply, err := lister.ListConsentForms(ctx, request)
	if err != nil || reply == nil || providerexecutor.Busy(reply.GetIssue()) {
		return ConsentFormList{}, errCatalogUnavailable
	}
	if reply.GetIssue().GetKind() != integrationv1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		return ConsentFormList{}, ErrOptionsAccess
	}
	return ConsentFormList{Forms: reply.GetForms(), Incomplete: reply.GetIncomplete()}, nil
}
