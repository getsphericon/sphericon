package config

import "errors"

// Turnstile is the operator's Cloudflare Turnstile keys, the bot check of the Sign-up, the
// verification resend and the password recovery request (ADR 0237). Both empty leaves the check
// off and no call leaves the Instance; one without the other stops the start.
type Turnstile struct {
	// The site key of the Turnstile widget, public: the sign-up, verification and password recovery
	// pages render the widget with it. Set together with `SPHERICON_TURNSTILE_SECRET_KEY`; both
	// empty turns the bot check off.
	SiteKey string `env:"SPHERICON_TURNSTILE_SITE_KEY"`
	// The secret key of the Turnstile widget, with which the server verifies each token with
	// Cloudflare before the request does anything. Set together with `SPHERICON_TURNSTILE_SITE_KEY`.
	SecretKey string `env:"SPHERICON_TURNSTILE_SECRET_KEY"`
}

// Enabled reports whether the keys are set, so the bot check is on.
func (t Turnstile) Enabled() bool { return t.SiteKey != "" && t.SecretKey != "" }

// validate refuses one key without the other, naming the missing one.
func (t Turnstile) validate() error {
	switch {
	case t.SiteKey != "" && t.SecretKey == "":
		return errors.New("SPHERICON_TURNSTILE_SECRET_KEY is required when SPHERICON_TURNSTILE_SITE_KEY is set")
	case t.SiteKey == "" && t.SecretKey != "":
		return errors.New("SPHERICON_TURNSTILE_SITE_KEY is required when SPHERICON_TURNSTILE_SECRET_KEY is set")
	}
	return nil
}
