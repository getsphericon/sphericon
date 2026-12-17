package connections

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/getsphericon/integrations/smtp"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
)

// SMTPAccount describes the live relay authorization of a Connection.
type SMTPAccount struct {
	Provider, Host, Username, Password string
	Port                               int
	// Settings are the account's fields as its Provider's adapter takes them.
	Settings map[string]string
}

// AuthorizeSMTP resolves an SMTP relay's authorization within its Workspace.
func (m *Module) AuthorizeSMTP(ctx context.Context, s *ent.Scoped, id int64, active bool) (SMTPAccount, error) {
	query := s.Connection().Query().Where(connection.ID(id), connection.ProviderIDIn(smtp.ID, smtp.MailgunID, smtp.PostmarkID))
	if active {
		query.Where(connection.Paused(false))
	}
	row, err := query.Select(connection.FieldProviderID, connection.FieldAuthorizationEncrypted, connection.FieldSettingsVersion).Only(ctx)
	if ent.IsNotFound(err) {
		return SMTPAccount{}, ErrNotFound
	}
	if err != nil {
		return SMTPAccount{}, err
	}
	if row.SettingsVersion != 1 {
		return SMTPAccount{}, errSettingsChanged
	}
	raw, err := m.cipher.Decrypt(row.AuthorizationEncrypted)
	if err != nil {
		return SMTPAccount{}, err
	}
	var settings map[string]string
	if err := json.Unmarshal(raw, &settings); err != nil {
		return SMTPAccount{}, err
	}
	port, err := strconv.Atoi(settings["port"])
	if err != nil {
		return SMTPAccount{}, errSettingsChanged
	}
	return SMTPAccount{
		Provider: row.ProviderID, Host: smtp.Host(row.ProviderID, settings), Port: port,
		Username: settings["username"], Password: settings["password"], Settings: settings,
	}, nil
}
