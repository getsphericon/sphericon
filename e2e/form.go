//go:build e2e

package e2e

import (
	"encoding/json"
	"time"

	altcha "github.com/altcha-org/altcha-lib-go/v2"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// signupForm is the content of a form that asks for an email address and nothing else.
const signupForm = `{"root":{"props":{
	"theme":{"background":"#ffffff","text":"#172b4d","accent":"#1459c7","accentText":"#ffffff"},
	"capture":[{"type":"Email","props":{"id":"email","label":"Email"}},
		{"type":"Button","props":{"id":"submit","label":"Join","action":"submit"}}],
	"success":[{"type":"Text","props":{"id":"thanks","text":"Check your inbox."}}]
}},"content":[]}`

// PublishSignupForm creates an On-site form that asks every visitor for an email address and publishes it,
// as the owner does in the form editor. It returns the form's id.
func (w *Workspace) PublishSignupForm() siteapi.EntityID {
	w.t.Helper()
	form, err := w.site.SiteOnsiteFormsCreate(w.t.Context(), &siteapi.SiteOnsiteFormCreateInput{
		Name:       siteapi.Name("e2e form " + uniq()),
		Definition: siteapi.SiteOnsiteFormDefinition{Content: jx.Raw(signupForm), Audience: siteapi.SiteOnsiteFormAudienceEveryone},
	}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err, "create the form")
	_, err = w.site.SiteOnsiteFormsPublish(w.t.Context(), &siteapi.RevisionInput{Revision: form.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: w.workspaceID, OnsiteFormID: form.ID})
	require.NoError(w.t, err, "publish the form")
	return form.ID
}

// fillTime is how long SubmitForm's visitor takes over the form: one that fills it sooner than a person can
// is answered as any other and recorded as spam.
const fillTime = 10 * time.Second

// SubmitForm is what the tracking snippet does when a visitor of the customer's site leaves an email address
// in the form: it reads the live version, solves the challenge of this filling and submits the answer.
// It moves the application's clock, which the suite shares, back while the form is shown, so only a
// scenario that is not parallel calls it.
func (w *Workspace) SubmitForm(id siteapi.EntityID, email string) {
	w.t.Helper()
	ctx := w.t.Context()
	forms, err := formsapi.NewClient(w.env.BaseURL + "/forms")
	require.NoError(w.t, err)
	key, form, filling := w.readWorkspace().CollectKey, formsapi.EntityID(id), "filling-"+uniq()
	read, err := forms.FormConfigRead(ctx, formsapi.FormConfigReadParams{Key: key})
	config := ok[formsapi.FormConfigHeaders](w.t, "read the live forms", read, err)
	live, found := lo.Find(config.Response.Forms, func(f formsapi.PublishedForm) bool { return f.ID == form })
	require.True(w.t, found, "the form is live")

	w.env.clockOffset.Store(int64(-fillTime))
	challenge, err := forms.FormChallengeCreate(ctx, formsapi.FormChallengeCreateParams{Key: key, ID: form, Version: live.Version, SubmissionID: filling})
	w.env.clockOffset.Store(0)
	require.NoError(w.t, err, "ask for the form's challenge")

	submitted, err := forms.FormSubmissionCreate(ctx, &formsapi.FormSubmitInput{
		Key: key, ID: form, Version: live.Version, SubmissionID: filling,
		Email: formsapi.NewOptEmailAddress(formsapi.EmailAddress(email)), Proof: w.solve(challenge),
	})
	require.NoError(w.t, err, "submit the form")
	require.Equal(w.t, formsapi.FormSubmissionOutcomeAccepted, submitted.Outcome)
}

// solve is the proof of work a browser finds for the challenge.
func (w *Workspace) solve(challenge *formsapi.FormChallenge) formsapi.FormProof {
	w.t.Helper()
	signed := formsapi.FormSignedChallenge{Parameters: challenge.Parameters, Signature: challenge.Signature}
	raw, err := signed.MarshalJSON()
	require.NoError(w.t, err)
	var puzzle altcha.Challenge
	require.NoError(w.t, json.Unmarshal(raw, &puzzle))
	solution, err := altcha.SolveChallenge(altcha.SolveChallengeOptions{Challenge: puzzle, DeriveKey: altcha.DeriveKeySHA()})
	require.NoError(w.t, err)
	require.NotNil(w.t, solution, "the challenge has a solution")
	return formsapi.FormProof{Challenge: signed, Solution: formsapi.FormSolution{Counter: solution.Counter, DerivedKey: solution.DerivedKey}}
}
