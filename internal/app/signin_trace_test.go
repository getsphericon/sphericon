package app_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTheSignInClientTracesTheProviderExchange(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	propagator := propagation.TraceContext{}
	otel.SetTextMapPropagator(propagator)
	ctx, parent := tp.Tracer("test").Start(t.Context(), "sign in")
	t.Cleanup(func() { parent.End() })

	type request struct {
		path   string
		remote trace.SpanContext
	}
	received := make(chan request, 10)
	fake := testhelper.NewFakeSignin(t, func(r *http.Request) {
		remote := trace.SpanContextFromContext(propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header)))
		received <- request{path: r.URL.Path, remote: remote}
	})
	env := testhelper.Setup(t, testhelper.WithSigninGitHub(fake))
	providers := testhelper.Module[*signinprovider.Providers](env)
	redirect, flow, err := providers.Start("github", "/")
	require.NoError(t, err)
	const email = "octo@example.test"
	callback, err := url.Parse(fake.Authorize(t, redirect, testhelper.SigninIdentity{
		Subject: "583231", Login: "octo", Email: email, EmailVerified: true,
	}))
	require.NoError(t, err)
	code := callback.Query().Get("code")
	profile, err := providers.Complete(ctx, flow, code)
	require.NoError(t, err)
	assert.Equal(t, email, profile.Email)

	spans := recorder.Ended()
	wantPaths := []string{"/token", "/user", "/user/emails"}
	paths := make([]string, 0, len(wantPaths))
	for range wantPaths {
		hit := testhelper.Receive(t, received, "the sign-in provider received a request")
		paths = append(paths, hit.path)
		span, ok := lo.Find(spans, func(span sdktrace.ReadOnlySpan) bool {
			return span.SpanContext().WithRemote(true).Equal(hit.remote)
		})
		require.True(t, ok, "the received traceparent identifies a completed client span")
		assert.Equal(t, trace.SpanKindClient, span.SpanKind())
		assert.Equal(t, parent.SpanContext(), span.Parent())
	}
	assert.ElementsMatch(t, wantPaths, paths)
}

func TestSharedGoogleSigningKeysAreFetchedOutsideTheCallbackTrace(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	propagator := propagation.TraceContext{}
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagator)
	ctx, parent := tp.Tracer("test").Start(t.Context(), "Google callback")
	t.Cleanup(func() { parent.End() })

	keys := make(chan trace.SpanContext, 1)
	fake := testhelper.NewFakeSignin(t, func(r *http.Request) {
		if r.URL.Path == "/keys" {
			keys <- trace.SpanContextFromContext(propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header)))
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
	assert.Equal(t, email, profile.Email)

	remote := testhelper.Receive(t, keys, "Google received the shared keys request")
	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().WithRemote(true).Equal(remote)
	})
	require.True(t, ok, "the received traceparent identifies a completed client span")
	hasParent := span.Parent().IsValid()
	assert.False(t, hasParent, "the shared fetch cannot belong to an individual callback")
}
