package providercatalog

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrOptionsAccess is a permanent refusal of a resource lookup by the Provider.
var ErrOptionsAccess = validation.Refuse("provider refused the option lookup", i18n.ErrorsProviderSettingsInvalid)

type ResourceOption struct {
	Value string
	Label string
}

type OptionsPage struct {
	Options       []ResourceOption
	NextPageToken string
}

func (m *Module) SenderOptions(ctx context.Context, request *integrationv1.ListOptionsRequest) (OptionsPage, error) {
	lister, ok := m.executor.(providerexec.OptionLister)
	if !ok {
		return OptionsPage{}, ErrSetupUnsupported
	}
	page, err := lister.ListOptions(ctx, request)
	if err != nil || page == nil || providerexecutor.Busy(page.GetIssue()) {
		return OptionsPage{}, errCatalogUnavailable
	}
	if page.GetIssue().GetKind() != integrationv1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		return OptionsPage{}, ErrOptionsAccess
	}
	if len(page.GetOptions()) > 100 || len(page.GetNextPageToken()) > 2048 {
		return OptionsPage{}, errCatalogUnavailable
	}
	options := make([]ResourceOption, 0, len(page.GetOptions()))
	for _, option := range page.GetOptions() {
		if option.GetValue() != "" && len(option.GetValue()) <= 256 && option.GetLabel() != "" && len(option.GetLabel()) <= 256 {
			options = append(options, ResourceOption{Value: option.GetValue(), Label: option.GetLabel()})
		}
	}
	return OptionsPage{Options: options, NextPageToken: page.GetNextPageToken()}, nil
}
