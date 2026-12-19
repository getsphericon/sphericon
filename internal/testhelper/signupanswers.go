package testhelper

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// The fixture Instance asks the Sign-up items of fixtures/signup_items.yml, so a request that sets
// up an account has to answer the required one, as a browser's form does. No client rewrites a
// request: a test that sets up an account states the answers it sends, through these values.

// RequiredSignupAnswers is the answers of a request that sets up an account on the fixture
// Instance as its form does: the required acceptance, ticked at its current version. A test that
// builds the JSON of such a request itself carries them as its "signupItems".
func RequiredSignupAnswers() []siteapi.SiteSignupItemAnswer {
	return []siteapi.SiteSignupItemAnswer{{
		Key:      siteapi.SignupItemKey(fixtures.ServiceTermsKey),
		Version:  siteapi.LegalDocumentLabel(fixtures.ServiceTermsCurrentLabel),
		Accepted: siteapi.NewOptBool(true),
	}}
}

// RequiredAnswers is RequiredSignupAnswers for a test that calls a module with the answers (a
// Sign-up, an Invitation's accept, the check of a form's answers).
func RequiredAnswers() []consentanswers.Answer {
	return []consentanswers.Answer{{Key: fixtures.ServiceTermsKey, Version: fixtures.ServiceTermsCurrentLabel, Accepted: true}}
}
