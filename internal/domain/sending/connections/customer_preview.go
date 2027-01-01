package connections

import (
	"context"
	"encoding/base64"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/syncedrecords"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// maxCustomerCursor is the longest cursor of a read of the store's customers a page may carry.
const maxCustomerCursor = 8192

var (
	errCustomerImportDisabled = validation.Conflict("connections: customer import disabled", i18n.ErrorsCustomerImportDisabled)
	errPreviewPage            = validation.Refuse("connections: the page token of a customer preview does not read", i18n.ErrorsProviderSettingsInvalid)
)

type CustomerPreviewInput struct {
	SyncMode   string
	Parameters map[string]string
	PageToken  string
}

type CustomerPreview struct {
	Fields        []syncedrecords.FieldExample
	NextPageToken string
}

// PreviewCustomerImport reads a page of the store's customers and shows the fields an import can take.
func (m *Module) PreviewCustomerImport(ctx context.Context, s *scoped.Scoped, target ImportTarget, in CustomerPreviewInput) (CustomerPreview, error) {
	checkpoint, err := base64.RawURLEncoding.DecodeString(in.PageToken)
	if err != nil || len(checkpoint) > maxCustomerCursor {
		return CustomerPreview{}, errPreviewPage
	}
	access, err := m.requireImportStream(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil {
		return CustomerPreview{}, err
	}
	if err := providercatalog.ValidateImportStream(access.stream, v1.ImportReader_IMPORT_READER_CUSTOMERS, in.SyncMode, in.Parameters); err != nil {
		return CustomerPreview{}, err
	}
	page, err := m.readImportPage(ctx, access.account, target.StreamID, ImportOptions{SyncMode: in.SyncMode, Parameters: in.Parameters}, checkpoint, nil)
	if err != nil {
		return CustomerPreview{}, err
	}
	preview := CustomerPreview{Fields: syncedrecords.FieldExamples(access.account.ProviderID(), page)}
	if !page.GetComplete() {
		preview.NextPageToken = base64.RawURLEncoding.EncodeToString(page.GetCheckpoint())
	}
	return preview, nil
}
