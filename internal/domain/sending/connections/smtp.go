package connections

import (
	"context"
	"strconv"

	"github.com/getsphericon/integrations/providers/smtp"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// SMTPAccount describes the live relay authorization of a Connection.
type SMTPAccount struct {
	Provider                 providers.ID
	Host, Username, Password string
	Port                     int
	// Settings are the account's fields as its Provider's adapter takes them.
	Settings map[string]string
}

// AuthorizeSMTP resolves an SMTP relay's authorization within its Workspace.
func (m *Module) AuthorizeSMTP(ctx context.Context, s *ent.Scoped, id int64, active bool) (SMTPAccount, error) {
	provider, settings, err := m.openAccount(ctx, s, id, active, smtp.ID, smtp.MailgunID, smtp.PostmarkID)
	if err != nil {
		return SMTPAccount{}, err
	}
	port, err := strconv.Atoi(settings["port"])
	if err != nil {
		return SMTPAccount{}, errSettingsChanged
	}
	return SMTPAccount{
		Provider: provider, Host: smtp.Host(string(provider), settings), Port: port,
		Username: settings["username"], Password: settings["password"], Settings: settings,
	}, nil
}
