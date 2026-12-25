package config

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// AccountURL is an account at a server written as one URL, `provider://username:password@host:port`: its
// scheme is the ID of a catalog Provider and its parts are the fields of those names in the Provider's
// account schema, which checks them.
type AccountURL string

// UnmarshalText refuses what is no such URL. Its error never repeats the value, which holds a password.
func (a *AccountURL) UnmarshalText(text []byte) error {
	u, err := url.Parse(string(text))
	if len(text) > 0 && (err != nil || u.Scheme == "" || u.Hostname() == "" || u.Port() == "" || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "") {
		return errors.New("must be a URL with a scheme, a host and a port, and the special characters of its user and password percent-encoded")
	}
	*a = AccountURL(text)
	return nil
}

// account is the Provider the URL names, with its account's fields as a JSON object.
func (a AccountURL) account() (providers.ID, string, error) {
	u, err := url.Parse(string(a))
	if err != nil {
		return "", "", errors.New("the account's URL does not parse")
	}
	fields := map[string]string{"host": u.Hostname(), "port": u.Port()}
	if username := u.User.Username(); username != "" {
		fields["username"] = username
	}
	if password, _ := u.User.Password(); password != "" {
		fields["password"] = password
	}
	raw, err := json.Marshal(fields)
	return providers.ID(u.Scheme), string(raw), err
}

// useSystemEmailURL makes SPHERICON_SYSTEM_EMAIL_URL the System sender's account, so what sends the
// Instance's own mail knows one way to configure it.
func (c *Config) useSystemEmailURL() error {
	if c.SystemEmailURL == "" {
		return nil
	}
	if c.SystemEmailProvider != "" || c.SystemEmailCredentials != "" {
		return errors.New("set either SPHERICON_SYSTEM_EMAIL_URL or SPHERICON_SYSTEM_EMAIL_PROVIDER with SPHERICON_SYSTEM_EMAIL_CREDENTIALS, not both")
	}
	provider, credentials, err := c.SystemEmailURL.account()
	if err != nil {
		return err
	}
	c.SystemEmailProvider, c.SystemEmailCredentials = provider, credentials
	return nil
}
