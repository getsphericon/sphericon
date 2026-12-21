package connections

import (
	"context"
	"strconv"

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

func (m *Module) Reception(ctx context.Context, s *ent.Scoped, id int64, appOrigin origin.Origin) (Reception, error) {
	row, err := readConnection(ctx, s, id, []string{connection.FieldReceptionKey, connection.FieldReceptionVerificationEncrypted})
	if err != nil {
		return Reception{}, err
	}
	settings, err := m.savedReception(row)
	return receptionAddress(id, row.ReceptionKey, appOrigin, settings.ConsentQuestions), err
}

func (m *Module) ConfigureReception(ctx context.Context, s *ent.Scoped, id int64, settings, consentQuestions map[string]string, appOrigin origin.Origin) (Reception, error) {
	row, err := readConnection(ctx, s, id, []string{connection.FieldProviderID})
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
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := l.Scope()
		current, err := readConnection(ctx, ts, id, []string{connection.FieldReceptionKey, connection.FieldManaged, connection.FieldCanChangeAuthorization})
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
		if err := ts.Connection().UpdateOneID(id).SetReceptionKey(key).SetReceptionVerificationEncrypted(sealed).Exec(ctx); err != nil {
			return err
		}
		return recordConnectionActivity(ctx, ts, pub, id, events.ActionConnectionConfigure, nil)
	})
	return receptionAddress(id, key, appOrigin, consentQuestions), err
}

// ReceptionVerification opens only the material that the callback signature needs.
func (m *Module) ReceptionVerification(ctx context.Context, row *ent.Connection) (map[string]string, []string, error) {
	definition, err := m.catalog.DirectReception(ctx, row.ProviderID)
	if err != nil {
		return nil, nil, err
	}
	settings, err := m.savedReception(row)
	if err != nil {
		return nil, nil, err
	}
	return settings.Verification, definition.GetRequestHeaders(), nil
}

// SelectedConsentAnswer recognizes the optional question this Workspace picked for the native form.
func (m *Module) SelectedConsentAnswer(ctx context.Context, row *ent.Connection, submission *v1.ConsentSubmission) (*v1.ConsentForm, *v1.ConsentAnswer, error) {
	if len(submission.GetAnswers()) == 0 {
		return nil, nil, nil
	}
	settings, err := m.savedReception(row)
	if err != nil {
		return nil, nil, err
	}
	questionID := settings.ConsentQuestions[submission.GetFormId()]
	if questionID == "" {
		return nil, nil, nil
	}
	var selected *v1.ConsentAnswer
	for _, answer := range submission.GetAnswers() {
		if answer.GetQuestionId() != questionID {
			continue
		}
		if selected != nil {
			return nil, nil, nil
		}
		selected = answer
	}
	if !selected.GetTicked() || selected.GetRequired() {
		return nil, nil, nil
	}
	reception, err := m.catalog.DirectReception(ctx, row.ProviderID)
	if err != nil {
		return nil, nil, err
	}
	form, question := providercatalog.ConsentQuestion(reception, submission.GetFormId(), questionID)
	if question == nil || question.GetRequired() {
		return nil, nil, nil
	}
	return form, selected, nil
}

func receptionAddress(id int64, key string, base origin.Origin, consentQuestions map[string]string) Reception {
	result := Reception{ConsentQuestions: consentQuestions}
	if key != "" {
		result.Address = new(paths.BusinessEventHookEndpoint.Link(strconv.FormatInt(id, 10), key).On(base))
	}
	return result
}

// BusinessEventConnection reads only the fields needed to apply an accepted delivery.
func (m *Module) BusinessEventConnection(ctx context.Context, s *ent.Scoped, id int64) (*ent.Connection, error) {
	return readConnection(ctx, s, id, []string{connection.FieldProviderID, connection.FieldExternalAccount, connection.FieldPaused, connection.FieldReceptionVerificationEncrypted})
}
