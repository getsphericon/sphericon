package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type ProviderOAuthApp struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

type ProviderOAuthApps map[providers.ID]ProviderOAuthApp

func (a *ProviderOAuthApps) UnmarshalText(raw []byte) error {
	var apps map[providers.ID]ProviderOAuthApp
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&apps); err != nil || apps == nil || decoder.Decode(new(any)) != io.EOF {
		return errors.New("expected an object of OAuth applications keyed by Provider ID")
	}
	for providerID, app := range apps {
		if providerID == "" || app.ClientID == "" || app.ClientSecret == "" {
			return errors.New("each OAuth application needs a Provider ID, clientId and clientSecret")
		}
	}
	*a = apps
	return nil
}
