package connections

import (
	"context"
	"crypto/rand"
	"maps"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/askedparameters"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// What a topic subscription keeps to verify its address and to clean up after itself: the secret of the
// address, the settings the service made, and the parameters asked for since the last confirmed change.
// The made settings, that secret among them, are secrets and leave this package only for the adapter.

// previousParametersBudget is what the earlier sets of parameters take of a request, which holds at
// most 256 KiB: the other half is left to the rest of it.
const previousParametersBudget = 128 << 10

// askedWith is askedparameters.With within the budget of a request.
func askedWith(asked []map[string]string, parameters map[string]string) []map[string]string {
	return askedparameters.With(asked, parameters, func(sets []map[string]string) bool {
		request := &v1.TopicSubscriptionRequest{}
		for _, values := range sets {
			request.PreviousParameters = append(request.PreviousParameters, &v1.TopicParameters{Values: values})
		}
		return proto.Size(request) <= previousParametersBudget
	})
}

// madeSettings are the verification settings made for the subscription row, by the service or by
// makeAddressSecret.
func (m *Module) madeSettings(row *ent.ConnectionTopicSubscription) (map[string]string, error) {
	if row == nil || row.VerificationSettingsEncrypted == "" {
		return map[string]string{}, nil
	}
	return secrets.OpenJSON[map[string]string](m.cipher, row.VerificationSettingsEncrypted)
}

// topicVerification is what verifies the callbacks to the address of the subscription row, nil for
// the Connection's own address: its reception settings, with the made ones over them.
func (m *Module) topicVerification(connection *ent.Connection, row *ent.ConnectionTopicSubscription) (map[string]string, error) {
	reception, err := m.savedReception(connection)
	if err != nil {
		return nil, err
	}
	made, err := m.madeSettings(row)
	if err != nil {
		return nil, err
	}
	settings := map[string]string{}
	maps.Copy(settings, reception.Verification)
	maps.Copy(settings, made)
	return settings, nil
}

// makeAddressSecret saves the secret of the subscription's address in row before the Provider is first told
// of it, where the Provider takes one: an answer that is lost then loses no secret. It stays as long as the
// address does.
func (m *Module) makeAddressSecret(ctx context.Context, s *scoped.Scoped, reception *v1.EventReception, row *ent.ConnectionTopicSubscription) error {
	name := reception.GetAddressSecretSetting()
	if name == "" || !row.DesiredActive {
		return nil
	}
	made, err := m.madeSettings(row)
	if err != nil || made[name] != "" {
		return err
	}
	made[name] = rand.Text()
	sealed, err := secrets.SealJSON(m.cipher, made)
	if err != nil {
		return err
	}
	// The change that took this one over makes its own.
	err = s.ConnectionTopicSubscription().UpdateOneID(row.ID).Where(connectiontopicsubscription.Operation(row.Operation)).
		SetVerificationSettingsEncrypted(sealed).Exec(ctx)
	if err != nil {
		return err
	}
	row.VerificationSettingsEncrypted = sealed
	return nil
}

// keepMadeSettings seals what the answer to sent made into current, also an answer that carries an
// issue: the webhook can exist although a later step failed. The answer of a change another took
// over adds to a subscription that has none, and replaces nothing.
func (m *Module) keepMadeSettings(ctx context.Context, s *scoped.Scoped, current, sent *ent.ConnectionTopicSubscription, answered map[string]string) error {
	if len(answered) == 0 || current.Operation != sent.Operation && current.VerificationSettingsEncrypted != "" {
		return nil
	}
	made, err := m.madeSettings(current)
	if err != nil {
		return err
	}
	maps.Copy(made, answered)
	sealed, err := secrets.SealJSON(m.cipher, made)
	if err != nil {
		return err
	}
	return s.ConnectionTopicSubscription().UpdateOneID(current.ID).SetVerificationSettingsEncrypted(sealed).Exec(ctx)
}

// forgetMadeSettings drops the made settings of the names the Member has just given a value of.
func (m *Module) forgetMadeSettings(ctx context.Context, s *scoped.Scoped, row *ent.ConnectionTopicSubscription, names []string) error {
	made, err := m.madeSettings(row)
	if err != nil {
		return err
	}
	kept := len(made)
	for _, name := range names {
		delete(made, name)
	}
	if len(made) == kept {
		return nil
	}
	sealed, err := secrets.SealJSON(m.cipher, made)
	if err != nil {
		return err
	}
	return s.ConnectionTopicSubscription().UpdateOneID(row.ID).SetVerificationSettingsEncrypted(sealed).Exec(ctx)
}

// changedSettings are the names whose value next changes or drops.
func changedSettings(previous, next map[string]string) []string {
	var names []string
	for name, value := range next {
		if previous[name] != value {
			names = append(names, name)
		}
	}
	for name := range previous {
		if _, ok := next[name]; !ok {
			names = append(names, name)
		}
	}
	return names
}
