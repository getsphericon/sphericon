package app_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSharedGoogleSigningKeysAreFetchedOutsideTheCallbackTrace(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	ctx, _ := testhelper.TracedParent(t, "Google callback")

	keys := make(chan trace.SpanContext, 1)
	fake := testhelper.NewFakeSignin(t, func(r *http.Request) {
		if r.URL.Path == "/keys" {
			keys <- testhelper.RemoteSpan(r)
		}
	})
	env := testhelper.Setup(t, testhelper.WithSignin(fake))
	providers := testhelper.Module[*signinprovider.Providers](env)
	redirect, flow, err := providers.Start("google", "/")
	require.NoError(t, err)
	const email = "alice@gmail.com"
	callback, err := url.Parse(fake.Authorize(t, redirect, testhelper.SigninIdentity{
		Subject: "583231", Email: email, EmailVerified: true,
	}))
	require.NoError(t, err)
	code := callback.Query().Get("code")
	profile, err := providers.Complete(ctx, flow, code)
	require.NoError(t, err)
	assert.Equal(t, email, profile.Email.String())

	remote := testhelper.Receive(t, keys, "Google received the shared keys request")
	span := testhelper.SpanByRemote(t, recorder, remote)
	hasParent := span.Parent().IsValid()
	assert.False(t, hasParent, "the shared fetch cannot belong to an individual callback")
}
