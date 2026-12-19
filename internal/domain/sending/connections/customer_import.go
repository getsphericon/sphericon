package connections

import (
	"context"
	"slices"

	"github.com/getsphericon/integrations/providers/shopify"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
)

// CustomerImportSettings is the saved policy for a store's customer fields.
type CustomerImportSettings struct {
	Mode   customerimportmode.Mode
	Fields []string
}

func (m *Module) CustomerImportSettings(ctx context.Context, s *ent.Scoped, id int64) (CustomerImportSettings, error) {
	row, err := s.Connection().Query().Where(connection.ID(id), connection.ProviderID(shopify.ID)).
		Select(connection.FieldCustomerImportMode, connection.FieldCustomerImportFields).Only(ctx)
	if ent.IsNotFound(err) {
		return CustomerImportSettings{}, ErrNotFound
	}
	if err != nil {
		return CustomerImportSettings{}, err
	}
	return CustomerImportSettings{Mode: row.CustomerImportMode, Fields: slices.Clone(row.CustomerImportFields)}, nil
}

func (m *Module) SaveCustomerImportSettings(ctx context.Context, s *ent.Scoped, id int64, settings CustomerImportSettings) error {
	_, err := s.Connection().UpdateOneID(id).
		Where(connection.ProviderID(shopify.ID), connection.DiscardedAtIsNil()).
		SetCustomerImportMode(settings.Mode).SetCustomerImportFields(settings.Fields).Save(ctx)
	if ent.IsNotFound(err) {
		return ErrNotFound
	}
	return err
}
