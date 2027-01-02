package providercatalog

import (
	"context"
	"errors"
	"maps"
	"slices"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// DirectReception returns the selected executor's reception definition.
func (m *Module) DirectReception(ctx context.Context, provider providers.ID) (*v1.EventReception, error) {
	source, err := m.DataSource(ctx, provider)
	if err != nil {
		return nil, err
	}
	reception := source.GetReceiveEvents()
	if reception.GetMode() != v1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT {
		return nil, ErrSetupUnsupported
	}
	return reception, nil
}

// ValidateReceptionSettings uses the same closed, string-valued schema as the setup form.
func ValidateReceptionSettings(definition *v1.EventReception, values map[string]string) error {
	schema, err := validateReceptionFields(definition.GetSettingsSchemaJson(), values)
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		return schema.Place(fields)
	}
	return err
}

// MergeReceptionSettings are the verification settings an edit saves: the submitted ones, the saved secrets left
// blank, which no screen shows, and what another release of the adapter saved (Schema.Known).
func MergeReceptionSettings(definition *v1.EventReception, saved map[string]string, in Fields) (map[string]string, error) {
	schema, err := parseUseSchema(definition.GetSettingsSchemaJson())
	if err != nil || schema == nil {
		submitted := in.joined()
		return submitted, ValidateReceptionSettings(definition, submitted)
	}
	submitted, refusal := schema.Join(in)
	if refusal != nil {
		return nil, refusal
	}
	merged := map[string]string{}
	for name, value := range saved {
		if schema.IsSecret(name) {
			merged[name] = value
		}
	}
	for name, value := range submitted {
		if value != "" {
			merged[name] = value
		}
	}
	if err := ValidateReceptionSettings(definition, merged); err != nil {
		return nil, err
	}
	maps.Copy(merged, schema.Unknown(saved))
	return merged, nil
}

// HoldsReceptionSecrets says whether values hold every secret the definition names, required or not: what
// the callbacks are checked by. A definition that names none needs none.
func HoldsReceptionSecrets(definition *v1.EventReception, values map[string]string) bool {
	schema, err := parseUseSchema(definition.GetSettingsSchemaJson())
	if err != nil {
		return false
	}
	if schema == nil {
		return true
	}
	for name := range schema.Properties {
		if schema.IsSecret(name) && values[name] == "" {
			return false
		}
	}
	return true
}

func ValidateTopicParameters(raw string, values map[string]string) error {
	_, err := validateReceptionFields(raw, values)
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		return fields.Under(fieldname.Parameters)
	}
	return err
}

// KeptTopicParameters are the parameters an edit saves: the submitted ones over the saved ones the
// schema does not name (Schema.Known).
func KeptTopicParameters(raw string, saved, submitted map[string]string) map[string]string {
	schema, err := parseUseSchema(raw)
	if err != nil || schema == nil {
		return submitted
	}
	kept := schema.Unknown(saved)
	if len(kept) == 0 {
		return submitted
	}
	maps.Copy(kept, submitted)
	return kept
}

// ValidateStoredTopicParameters judges saved parameters by those the schema names (Schema.Known).
func ValidateStoredTopicParameters(raw string, values map[string]string) error {
	if schema, err := parseUseSchema(raw); err == nil && schema != nil {
		values = schema.Known(values)
	}
	return ValidateTopicParameters(raw, values)
}

// validateReceptionFields answers the schema beside a refusal too, for the caller that places it.
func validateReceptionFields(raw string, values map[string]string) (*Schema, error) {
	schema, err := parseUseSchema(raw)
	if err != nil {
		return nil, invalidSetup()
	}
	if schema == nil {
		if len(values) != 0 {
			return nil, invalidSetup()
		}
		return nil, nil
	}
	err = schema.Validate(values)
	return schema, err
}

// ShownValues are the values a screen may show: those the schema names, without its secrets.
func ShownValues(raw string, values map[string]string) map[string]string {
	result := make(map[string]string)
	schema, err := parseUseSchema(raw)
	if err != nil || schema == nil {
		return result
	}
	for name, value := range values {
		if _, known := schema.Properties[name]; known && !schema.IsSecret(name) {
			result[name] = value
		}
	}
	return result
}

func (m *Module) SubscriptionTopics(ctx context.Context, provider providers.ID) ([]*v1.SubscriptionTopic, error) {
	source, err := m.DataSource(ctx, provider)
	if err != nil {
		return nil, err
	}
	return source.GetSubscriptionTopics(), nil
}

// DataSource is what the Provider declares of the data it offers, nil when it offers none.
func (m *Module) DataSource(ctx context.Context, provider providers.ID) (*v1.DataSourceDefinition, error) {
	observation, err := m.observationOf(ctx, provider)
	if err != nil {
		return nil, err
	}
	return observation.Manifest.GetDataSource(), nil
}

// ValidateConsentQuestions accepts only questions the native reception declares.
func ValidateConsentQuestions(reception *v1.EventReception, selections map[string]string) error {
	for formID, questionID := range selections {
		if _, question := ConsentQuestion(reception, formID, questionID); question == nil {
			return validation.RefuseField(validation.Nested(fieldname.ConsentQuestions, formID),
				"unknown consent question", i18n.ErrorsProviderSettingsInvalid)
		}
	}
	return nil
}

func ConsentQuestion(reception *v1.EventReception, formID, questionID string) (*v1.ConsentForm, *v1.ConsentQuestion) {
	for _, form := range reception.GetConsentForms() {
		if form.GetId() != formID {
			continue
		}
		for _, question := range form.GetQuestions() {
			if question.GetId() == questionID {
				return form, question
			}
		}
		break
	}
	return nil, nil
}

// RequireAccountOrigin refuses the binding of an account that is neither connected by its Provider's
// manifest (connectsAccount) nor of a Provider that asks nothing of an account.
func (s Setup) RequireAccountOrigin() error {
	if !s.ConnectsAccount && !s.AccountFree {
		return ErrSetupUnsupported
	}
	return nil
}

// RequireConnectableAccount refuses to list the options of a setting of an account that the Member does
// not connect (connectsAccount).
func (s Setup) RequireConnectableAccount() error {
	if !s.ConnectsAccount || s.Account == nil {
		return ErrSetupUnsupported
	}
	return nil
}

// RequireSMS refuses the account of a Provider that describes no SMS senders.
func (s Setup) RequireSMS() error {
	if s.SMS == nil {
		return ErrSetupUnsupported
	}
	return nil
}

func (s Setup) RequireAccountCheck() error {
	if s.AccountFree {
		return ErrSetupUnsupported
	}
	return nil
}

func ImportStream(source *v1.DataSourceDefinition, id string) (*v1.ImportStream, error) {
	for _, stream := range source.GetImportStreams() {
		if stream.GetId() == id {
			return stream, nil
		}
	}
	return nil, ErrSetupUnsupported
}

func RequireTopic(source *v1.DataSourceDefinition, id string) error {
	for _, topic := range source.GetSubscriptionTopics() {
		if topic.GetId() == id {
			return nil
		}
	}
	return ErrSetupUnsupported
}

func ValidateImportStream(stream *v1.ImportStream, reader v1.ImportReader, mode string, params map[string]string) error {
	if stream.GetReader() != reader {
		return ErrSetupUnsupported
	}
	if !slices.Contains(stream.GetSyncModes(), mode) {
		return validation.RefuseField(fieldname.SyncMode, "import stream sync mode unsupported", i18n.ErrorsProviderSettingsInvalid)
	}
	return ValidateOperationParameters(stream.GetParametersSchemaJson(), params)
}
