package connections

import (
	"context"
	"errors"
	"maps"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// Reception is safe setup metadata. The verification material is write-only.
type Reception struct {
	Address *string
	// Configured says that the verification settings were saved. Until then a callback that needs them is
	// refused.
	Configured bool
	// Settings are the saved verification settings without the secrets.
	Settings         map[string]string
	ConsentQuestions map[string]string
}

type receptionSettings struct {
	Verification     map[string]string `json:"verification"`
	ConsentQuestions map[string]string `json:"consentQuestions"`
}

func (m *Module) savedReception(row *ent.Connection) (receptionSettings, error) {
	settings := receptionSettings{ConsentQuestions: map[string]string{}}
	if row.ReceptionVerificationEncrypted == "" {
		return settings, nil
	}
	settings, err := secrets.OpenJSON[receptionSettings](m.cipher, row.ReceptionVerificationEncrypted)
	if settings.ConsentQuestions == nil {
		settings.ConsentQuestions = map[string]string{}
	}
	return settings, err
}

func (m *Module) Reception(ctx context.Context, s *ent.Scoped, id int64, ingest origin.Origin) (Reception, error) {
	row, err := readConnection(ctx, s, id, []string{connection.FieldProviderID, connection.FieldReceptionKey, connection.FieldReceptionVerificationEncrypted})
	if err != nil {
		return Reception{}, err
	}
	settings, err := m.savedReception(row)
	if err != nil {
		return Reception{}, err
	}
	var definition *v1.EventReception
	if len(settings.Verification) != 0 {
		definition, err = m.catalog.DirectReception(ctx, row.ProviderID)
	}
	result := receptionOf(row.ReceptionKey, ingest, definition, settings)
	result.Configured = row.ReceptionVerificationEncrypted != ""
	return result, err
}

type ConfigureReceptionInput struct {
	Settings         map[string]string
	ConsentQuestions map[string]string
	Origin           origin.Origin
}

func (m *Module) ConfigureReception(ctx context.Context, s *ent.Scoped, id int64, in ConfigureReceptionInput) (Reception, error) {
	consentQuestions := in.ConsentQuestions
	row, err := readConnection(ctx, s, id, []string{connection.FieldProviderID, connection.FieldReceptionVerificationEncrypted})
	if err != nil {
		return Reception{}, err
	}
	topics, err := m.catalog.SubscriptionTopics(ctx, row.ProviderID)
	if err != nil {
		return Reception{}, err
	}
	definition, err := m.catalog.DirectReception(ctx, row.ProviderID)
	if err != nil {
		return Reception{}, err
	}
	if err := m.checkConsentQuestions(ctx, s, row, definition, consentQuestions); err != nil {
		return Reception{}, err
	}
	if consentQuestions == nil {
		consentQuestions = map[string]string{}
	}
	accepted := receptionSettings{ConsentQuestions: consentQuestions}
	var key string
	var renewed []topicCall
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		current, err := readConnection(ctx, ts, id, []string{connection.FieldReceptionKey, connection.FieldReceptionVerificationEncrypted, connection.FieldManaged, connection.FieldCanChangeAuthorization})
		if err != nil {
			return err
		}
		if current.Managed && !current.CanChangeAuthorization {
			return errManagedAction
		}
		key = current.ReceptionKey
		// A Connection has its key from its creation. One made by an earlier release has none, and gets
		// it here, so no migration writes keys.
		if key == "" {
			key = credentials.GenerateIngestKey()
		}
		saved, err := m.savedReception(current)
		if err != nil {
			return err
		}
		accepted.Verification, err = providercatalog.MergeReceptionSettings(definition, saved.Verification, in.Settings)
		if err != nil {
			return err
		}
		sealed, err := secrets.SealJSON(m.cipher, accepted)
		if err != nil {
			return err
		}
		if !maps.Equal(saved.Verification, accepted.Verification) {
			renewed, err = m.renewSubscriptions(ctx, ts, id, topics, changedSettings(saved.Verification, accepted.Verification))
			if err != nil {
				return err
			}
		}
		return ts.Connection().UpdateOneID(id).SetReceptionKey(key).SetReceptionVerificationEncrypted(sealed).Exec(ctx)
	})
	if err != nil {
		return Reception{}, err
	}
	result := receptionOf(key, in.Origin, definition, accepted)
	result.Configured = true
	if len(renewed) == 0 {
		return result, nil
	}
	account, err := m.GetAccountBinding(ctx, s, id, false)
	if err != nil {
		return Reception{}, err
	}
	for _, subscription := range renewed {
		if _, err := m.applyTopicSubscription(ctx, s, account, subscription); err != nil {
			return Reception{}, err
		}
	}
	return result, nil
}

// checkConsentQuestions accepts the picked questions the service's forms have. Forms of the account are read from
// the service, outside every transaction, and only for a pick that changes: a saved one stands though its form has
// since been archived, and an unavailable service does not keep the rest from being saved.
func (m *Module) checkConsentQuestions(ctx context.Context, s *ent.Scoped, row *ent.Connection, definition *v1.EventReception, picks map[string]string) error {
	if !definition.GetAccountConsentForms() {
		return providercatalog.ValidateConsentQuestions(definition, picks)
	}
	saved, err := m.savedReception(row)
	if err != nil {
		return err
	}
	changed := maps.Clone(picks)
	maps.DeleteFunc(changed, func(form, question string) bool { return saved.ConsentQuestions[form] == question })
	if len(changed) == 0 {
		return nil
	}
	list, err := m.ConsentForms(ctx, s, row.ID)
	if err != nil {
		return err
	}
	return list.Validate(changed)
}

// ConsentForms reads the forms of the Connection's account whose questions can record consent.
func (m *Module) ConsentForms(ctx context.Context, s *ent.Scoped, id int64) (providercatalog.ConsentFormList, error) {
	binding, err := m.GetAccountBinding(ctx, s, id, false)
	if err != nil {
		return providercatalog.ConsentFormList{}, err
	}
	if err := providercatalog.RequireAccountConsentForms(binding.definition, binding.accountFree); err != nil {
		return providercatalog.ConsentFormList{}, err
	}
	return m.catalog.ConsentForms(ctx, &v1.ListConsentFormsRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version, AccountId: binding.AccountID,
		Credentials: binding.Credentials, Oauth: binding.OAuth,
	})
}

// ErrReceptionNotSaved refuses a callback that nothing can verify yet: the Provider's reception requires
// settings and the Member has saved none.
var ErrReceptionNotSaved = errors.New("connections: event reception is not configured")

// awaitsReceptionSettings says that row cannot receive until its settings are saved. A Provider that asks
// the person for no setting makes what verifies its callbacks itself.
func awaitsReceptionSettings(reception *v1.EventReception, row *ent.Connection) bool {
	return row.ReceptionVerificationEncrypted == "" && providercatalog.ValidateReceptionSettings(reception, nil) != nil
}

type Verification struct {
	Settings map[string]string
	Headers  []string
}

// ReceptionVerification opens only the material that the signature of a callback needs, at the
// address key names.
func (m *Module) ReceptionVerification(ctx context.Context, s *ent.Scoped, row *ent.Connection, key string) (Verification, error) {
	reception, err := m.catalog.DirectReception(ctx, row.ProviderID)
	if err != nil {
		return Verification{}, err
	}
	if awaitsReceptionSettings(reception, row) {
		return Verification{}, ErrReceptionNotSaved
	}
	var subscription *ent.ConnectionTopicSubscription
	if key != row.ReceptionKey {
		subscription, err = s.ConnectionTopicSubscription().Query().
			Where(connectiontopicsubscription.ConnectionID(row.ID), connectiontopicsubscription.CallbackKey(key)).Only(ctx)
		if err != nil {
			return Verification{}, err
		}
	}
	settings, err := m.topicVerification(row, subscription)
	if err != nil {
		return Verification{}, err
	}
	manifest, err := m.manifestOf(ctx, row.ProviderID)
	if err != nil {
		return Verification{}, err
	}
	return Verification{Settings: settings, Headers: manifest.GetRequestHeaders()}, nil
}

type ConsentSelection struct {
	Form   *v1.ConsentForm
	Answer *v1.ConsentAnswer
}

// SelectedConsentAnswer recognizes the optional question this Workspace picked for the native form.
func (m *Module) SelectedConsentAnswer(ctx context.Context, row *ent.Connection, submission *v1.ConsentSubmission) (ConsentSelection, error) {
	if len(submission.GetAnswers()) == 0 {
		return ConsentSelection{}, nil
	}
	settings, err := m.savedReception(row)
	if err != nil {
		return ConsentSelection{}, err
	}
	questionID := settings.ConsentQuestions[submission.GetFormId()]
	if questionID == "" {
		return ConsentSelection{}, nil
	}
	var selected *v1.ConsentAnswer
	for _, answer := range submission.GetAnswers() {
		if answer.GetQuestionId() != questionID {
			continue
		}
		if selected != nil {
			return ConsentSelection{}, nil
		}
		selected = answer
	}
	if !selected.GetTicked() || selected.GetRequired() {
		return ConsentSelection{}, nil
	}
	reception, err := m.catalog.DirectReception(ctx, row.ProviderID)
	if err != nil {
		return ConsentSelection{}, err
	}
	if reception.GetAccountConsentForms() {
		// The manifest names no form of an account: the answer read with the lead says what was asked.
		form := &v1.ConsentForm{Id: submission.GetFormId(), DisplayName: submission.GetFormName()}
		return ConsentSelection{Form: form, Answer: selected}, nil
	}
	form, question := providercatalog.ConsentQuestion(reception, submission.GetFormId(), questionID)
	if question == nil || question.GetRequired() {
		return ConsentSelection{}, nil
	}
	return ConsentSelection{Form: form, Answer: selected}, nil
}

func receptionOf(key string, base origin.Origin, definition *v1.EventReception, saved receptionSettings) Reception {
	result := Reception{
		Settings:         providercatalog.ShownValues(definition.GetSettingsSchemaJson(), saved.Verification),
		ConsentQuestions: saved.ConsentQuestions,
	}
	if key != "" {
		result.Address = new(hookAddress(key, base))
	}
	return result
}

// hookAddress is where a Connection's service delivers its events under key.
func hookAddress(key string, base origin.Origin) string {
	return paths.ConnectionHookEndpoint.Link(key).On(base)
}

// BusinessEventConnection reads only the fields needed to apply an accepted delivery.
func (m *Module) BusinessEventConnection(ctx context.Context, s *ent.Scoped, id int64) (*ent.Connection, error) {
	return readConnection(ctx, s, id, []string{connection.FieldProviderID, connection.FieldExternalAccount, connection.FieldPaused, connection.FieldReceptionVerificationEncrypted})
}

// DirectAddress is the Connection's own callback address, empty while it has none: one not saved yet,
// or one that was never given a key.
func (m *Module) DirectAddress(ctx context.Context, s *ent.Scoped, id int64, ingest origin.Origin) (string, error) {
	if id == 0 {
		return "", nil
	}
	row, err := readConnection(ctx, s, id, []string{connection.FieldReceptionKey})
	if err != nil || row.ReceptionKey == "" {
		return "", err
	}
	return hookAddress(row.ReceptionKey, ingest), nil
}
