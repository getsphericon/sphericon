package providercatalog

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
)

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
	if err != nil || page == nil || page.GetIssue() == integrationv1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE {
		return OptionsPage{}, errCatalogUnavailable
	}
	if page.GetIssue() != integrationv1.CheckIssue_CHECK_ISSUE_UNSPECIFIED {
		return OptionsPage{}, invalidSetup()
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
