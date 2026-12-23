package connections

import (
	"context"
	"maps"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// Reception is safe setup metadata. The verification material is write-only.
type Reception struct {
	Address          *string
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
	row, err := readConnection(ctx, s, id, []string{connection.FieldReceptionKey, connection.FieldReceptionVerificationEncrypted})
	if err != nil {
		return Reception{}, err
	}
	settings, err := m.savedReception(row)
	return receptionAddress(row.ReceptionKey, ingest, settings.ConsentQuestions), err
}

type ConfigureReceptionInput struct {
	Settings         map[string]string
	ConsentQuestions map[string]string
	Origin           origin.Origin
}

func (m *Module) ConfigureReception(ctx context.Context, s *ent.Scoped, id int64, in ConfigureReceptionInput) (Reception, error) {
	settings, consentQuestions := in.Settings, in.ConsentQuestions
	row, err := readConnection(ctx, s, id, []string{connection.FieldProviderID})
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
	if err := providercatalog.ValidateReceptionSettings(definition, settings); err != nil {
		return Reception{}, err
	}
	if err := providercatalog.ValidateConsentQuestions(definition, consentQuestions); err != nil {
		return Reception{}, err
	}
	if consentQuestions == nil {
		consentQuestions = map[string]string{}
	}
	sealed, err := secrets.SealJSON(m.cipher, receptionSettings{Verification: settings, ConsentQuestions: consentQuestions})
	if err != nil {
		return Reception{}, err
	}
	var key string
	var renewed []*ent.ConnectionTopicSubscription
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := l.Scope()
		current, err := readConnection(ctx, ts, id, []string{connection.FieldReceptionKey, connection.FieldReceptionVerificationEncrypted, connection.FieldManaged, connection.FieldCanChangeAuthorization})
		if err != nil {
			return err
		}
		if current.Managed && !current.CanChangeAuthorization {
			return errManagedAction
		}
		key = current.ReceptionKey
		if key == "" {
			key = credentials.GenerateIngestKey()
		}
		saved, err := m.savedReception(current)
		if err != nil {
			return err
		}
		if !maps.Equal(saved.Verification, settings) {
			renewed, err = m.renewSubscriptions(ctx, ts, id, topics)
			if err != nil {
				return err
			}
		}
		if err := ts.Connection().UpdateOneID(id).SetReceptionKey(key).SetReceptionVerificationEncrypted(sealed).Exec(ctx); err != nil {
			return err
		}
		return recordConnectionActivity(ctx, ts, pub, id, events.ActionConnectionConfigure, nil)
	})
	if err != nil || len(renewed) == 0 {
		return receptionAddress(key, in.Origin, consentQuestions), err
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
	return receptionAddress(key, in.Origin, consentQuestions), nil
}

type Verification struct {
	Settings map[string]string
	Headers  []string
}

// ReceptionVerification opens only the material that the callback signature needs.
func (m *Module) ReceptionVerification(ctx context.Context, row *ent.Connection) (Verification, error) {
	definition, err := m.catalog.DirectReception(ctx, row.ProviderID)
	if err != nil {
		return Verification{}, err
	}
	settings, err := m.savedReception(row)
	if err != nil {
		return Verification{}, err
	}
	return Verification{Settings: settings.Verification, Headers: definition.GetRequestHeaders()}, nil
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
	form, question := providercatalog.ConsentQuestion(reception, submission.GetFormId(), questionID)
	if question == nil || question.GetRequired() {
		return ConsentSelection{}, nil
	}
	return ConsentSelection{Form: form, Answer: selected}, nil
}

func receptionAddress(key string, base origin.Origin, consentQuestions map[string]string) Reception {
	result := Reception{ConsentQuestions: consentQuestions}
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
