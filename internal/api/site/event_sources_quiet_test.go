package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// hushedKey is the Key of Hushed's Segment Event source (fixtures/event_sources.yml).
const hushedKey = "omes_hushedsegmnt_hushed-segment-secret-000000000000000000"

const trackCall = `{"type":"track","event":"Course Started","userId":"quiet-1","messageId":%q}`

// postToSegment posts the call, with the message id, through Hushed's Segment Event source,
// and requires the status of the answer.
func postToSegment(t *testing.T, env *testhelper.TestEnv, call, messageID string, status int) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(fmt.Sprintf(call, messageID)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+hushedKey)
	rec := env.Serve(req)
	require.Equal(t, status, rec.Code, rec.Body.String())
}

func hushed() siteapi.EntityID { return testhelper.EID[siteapi.EntityID](fixtures.HushedID) }

// setupQuiet is the Instance on a clock that stands at the fixtures' present, three days after both
// Event sources of Hushed last delivered, and that moment.
func setupQuiet(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock, time.Time) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	now := env.FixturesNow().UTC().Truncate(time.Second)
	clock.Set(now)
	return env, clock, now.Add(-72 * time.Hour)
}

// quietInput is what a report says of a quiet input.
type quietInput struct {
	SourceID, InputID, Platform, Name string
}

var backendIsQuiet = []quietInput{{
	string(eid(fixtures.EventSourceEventInputsSegmentID)), string(eid(fixtures.EventInputsBackendID)), "segment", fixtures.EventInputsBackendName,
}}

// A Quiet Event source input is a Needs attention item (GLOSSARY) on both surfaces. Of the inputs that last
// delivered three days ago only the one a delivery could reach is: a disabled, an archived and a disconnected
// input are quiet on purpose.
func TestSiteAttentionNamesTheQuietEventSourceInput(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	ivy := env.SiteActor(t, fixtures.EventInputsOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.EventInputsID)}

	report, err := ivy.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	quiet := lo.Filter(report.Items, func(item siteapi.SiteAttentionItem, _ int) bool {
		return item.Kind == siteapi.AttentionKindEventSourceQuiet
	})
	inputs := lo.Map(quiet, func(item siteapi.SiteAttentionItem, _ int) quietInput {
		source, _ := item.Subject.Value.OneOf.GetSiteAttentionEventSourceSubject()
		return quietInput{string(source.ID), string(source.InputID), source.Platform, source.InputName}
	})
	require.Equal(t, backendIsQuiet, inputs)
	assert.Equal(t, siteapi.AttentionSeverityDegraded, quiet[0].Severity)
	assert.WithinDuration(t, env.FixturesNow().Add(-72*time.Hour), time.Time(quiet[0].Since.Value), time.Second)
}

func TestExternalAttentionNamesTheQuietEventSourceInput(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EventInputsID, apitokens.ScopeAttentionRead))

	report, err := reader.AttentionGet(t.Context())

	require.NoError(t, err)
	quiet := lo.Filter(report.Items, func(item externalapi.AttentionItem, _ int) bool {
		return item.Kind == externalapi.AttentionKindEventSourceQuiet
	})
	inputs := lo.Map(quiet, func(item externalapi.AttentionItem, _ int) quietInput {
		source, _ := item.Object.Value.OneOf.GetAttentionEventSourceObject()
		return quietInput{string(source.ID), string(source.InputID), source.Platform, source.InputName}
	})
	require.Equal(t, backendIsQuiet, inputs)
	assert.Equal(t, externalapi.AttentionSeverityDegraded, quiet[0].Severity)
	assert.WithinDuration(t, env.FixturesNow().Add(-72*time.Hour), time.Time(quiet[0].Since.Value), time.Second)
}
