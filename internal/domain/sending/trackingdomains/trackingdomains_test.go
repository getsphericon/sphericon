package trackingdomains_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackinghostchange"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackinghost"
)

const (
	edge   = testhelper.TrackingCNAMETarget
	secret = "probe-secret"
)

var clock = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

// probeAnswer is a Doer that answers every probe with one status and body.
type probeAnswer struct {
	status int
	body   string
	err    error
}

func (p probeAnswer) Do(req *http.Request) (*http.Response, error) {
	if p.err != nil {
		return nil, p.err
	}
	return &http.Response{StatusCode: p.status, Body: io.NopCloser(strings.NewReader(p.body)), Request: req}, nil
}

// answering is the probe a healthy edge gives every host: 200 and the value for the host asked.
type answering struct{}

func (answering) Do(req *http.Request) (*http.Response, error) {
	body := trackingdomains.ProbeValue(secret, req.URL.Hostname())
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

var down = probeAnswer{err: errors.New("connection refused")}

// atEdge is a DNS zone in which every host given is a CNAME to the edge whose ownership TXT names
// the fixture row of its owner (token fixture-<host>, ADR 0173).
func atEdge(hosts ...string) map[string]mockdns.Zone {
	zones := map[string]mockdns.Zone{}
	for _, h := range hosts {
		zones[h+"."] = mockdns.Zone{CNAME: edge + "."}
		zones[trackingdomains.OwnershipName(h)+"."] = mockdns.Zone{TXT: []string{"sphericon-tracking=fixture-" + h}}
	}
	return zones
}

// module builds the module the way the composition root does: what it publishes tells the Owners
// through the system mailbox.
func module(t *testing.T, env *testhelper.TestEnv, zones map[string]mockdns.Zone, probe trackingdomains.Doer) *trackingdomains.Module {
	t.Helper()
	dns := dnstest.Resolver(t, zones)
	return trackingdomains.New(env.Unscoped, env.Bus, trackingdomains.Config{
		Checker: &trackingdomains.Checker{
			Lookup: dns.LookupCNAME,
			TXT:    dns.LookupTXT,
			Target: edge,
			HTTP:   probe,
			Secret: secret,
		},
		OwnHosts: []string{"app.sphericon.test", "t.sphericon.test"},
		Now:      func() time.Time { return clock },
	})
}

func get(t *testing.T, env *testhelper.TestEnv, id int64) *ent.TrackingDomain {
	t.Helper()
	row, err := env.Unscoped.TrackingDomain.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

func gone(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	_, err := env.Unscoped.TrackingDomain.Get(t.Context(), id)
	if ent.IsNotFound(err) {
		return true
	}
	require.NoError(t, err)
	return false
}

func logged(t *testing.T, env *testhelper.TestEnv, host string) []trackinghost.ChangeState {
	t.Helper()
	rows, err := env.DB.TrackingHostChange.Query().Where(trackinghostchange.Host(host)).
		Order(ent.Asc(trackinghostchange.FieldID)).All(t.Context())
	require.NoError(t, err)
	out := make([]trackinghost.ChangeState, len(rows))
	for i, r := range rows {
		out[i] = r.State
	}
	return out
}

// changedDomains are the Tracking domains of the published changes, in the order they were published.
func changedDomains(changes []*sendingevents.TrackingDomainChanged) []int64 {
	return lo.Map(changes, func(c *sendingevents.TrackingDomainChanged, _ int) int64 { return c.TrackingDomainID })
}

// --- the host a Workspace may set ---

func TestCanonicalHostAcceptsASubdomainOnly(t *testing.T) {
	for raw, want := range map[string]string{
		"T.Example.COM.":         "t.example.com",
		"go.example.co.uk":       "go.example.co.uk",
		"fährte.bücher.de":       "xn--fhrte-gra.xn--bcher-kva.de",
		"t.brightpath.localhost": "t.brightpath.localhost",
	} {
		got, ok := trackingdomains.CanonicalHost(raw)
		assert.True(t, ok, raw)
		assert.Equal(t, want, got, raw)
	}
	for _, raw := range []string{"example.com", "example.co.uk", "co.uk", "com", "", "10.0.0.1", "t.exa mple.com"} {
		_, ok := trackingdomains.CanonicalHost(raw)
		assert.False(t, ok, raw)
	}
}

func TestSetRefusesAnInvalidOrOwnHost(t *testing.T) {
	env := testhelper.Setup(t)
	m := module(t, env, nil, nil)
	s := scoped.New(env.DB, fixtures.KramericaID)

	for host, want := range map[string]error{
		"":                   validation.ErrTooShort,
		"example.com":        trackingdomains.ErrInvalidHost,
		"app.sphericon.test": trackingdomains.ErrOwnHost,
		"t.sphericon.test":   trackingdomains.ErrOwnHost,
		edge:                 trackingdomains.ErrOwnHost,
	} {
		_, err := m.Set(t.Context(), s, host)
		require.ErrorIs(t, err, want, host)
		var refusal *validation.RefusalError
		require.ErrorAs(t, err, &refusal, host)
	}
}

func TestSetIsRefusedWhileTheFeatureIsOff(t *testing.T) {
	env := testhelper.Setup(t)
	m := trackingdomains.New(env.Unscoped, env.Bus, trackingdomains.Config{Now: time.Now})

	_, err := m.Set(t.Context(), scoped.New(env.DB, fixtures.KramericaID), "t.kramerica.test")
	require.ErrorIs(t, err, trackingdomains.ErrOff)
	assert.Empty(t, m.Target())
}

// --- set, change and remove ---

func TestSetWithNoTrackingDomainMakesItCurrentAndPending(t *testing.T) {
	env := testhelper.Setup(t)

	row, err := module(t, env, nil, nil).Set(t.Context(), scoped.New(env.DB, fixtures.KramericaID), "T.Kramerica.TEST")
	require.NoError(t, err)
	assert.Equal(t, "t.kramerica.test", row.Domain.Host)
	assert.Equal(t, trackinghost.Current, row.Domain.RotationState)
	assert.Equal(t, trackinghost.Pending, row.Domain.ServingState)
}

func TestSettingAHostTheWorkspaceUsesChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)

	row, err := module(t, env, nil, nil).Set(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainServingHost)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.TrackingDomainServingID, row.Domain.ID)
	replacement := get(t, env, fixtures.TrackingDomainReplacementID)
	assert.Equal(t, trackinghost.Replacement, replacement.RotationState)
}

// While the current host serves, a new one waits as the replacement and the pending one it
// replaces is discarded: one replacement at a time.
func TestSetWhileCurrentServesMakesTheReplacementAndDiscardsThePendingOne(t *testing.T) {
	env := testhelper.Setup(t)

	row, err := module(t, env, nil, nil).Set(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), "links.umbrella.test")
	require.NoError(t, err)
	assert.Equal(t, trackinghost.Replacement, row.Domain.RotationState)
	assert.Equal(t, trackinghost.Pending, row.Domain.ServingState)
	replacementGone := gone(t, env, fixtures.TrackingDomainReplacementID)
	assert.True(t, replacementGone)
	serving := get(t, env, fixtures.TrackingDomainServingID)
	assert.Equal(t, trackinghost.Current, serving.RotationState)
}

// A current host that does not serve keeps no mail on it: the new one takes its place at once,
// and the old one, which never served, is deleted.
func TestSetWhileCurrentDoesNotServeReplacesItAtOnce(t *testing.T) {
	env := testhelper.Setup(t)

	row, err := module(t, env, nil, nil).Set(t.Context(), scoped.New(env.DB, fixtures.InitechID), "links.initech.test")
	require.NoError(t, err)
	assert.Equal(t, trackinghost.Current, row.Domain.RotationState)
	verifiedGone := gone(t, env, fixtures.TrackingDomainDNSVerifiedID)
	assert.True(t, verifiedGone)
	verifiedLog := logged(t, env, fixtures.TrackingDomainDNSVerifiedHost)
	assert.Equal(t, []trackinghost.ChangeState{trackinghost.Removed}, verifiedLog)
}

// A retired host set again comes back, and one that still serves takes over at once: the
// current one is retired in its place and the Owners are told.
func TestSettingARetiredHostThatServesBringsItBackAtOnce(t *testing.T) {
	env := testhelper.Setup(t)

	row, err := module(t, env, nil, nil).Set(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainRetiredHost)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.TrackingDomainRetiredID, row.Domain.ID)
	assert.Equal(t, trackinghost.Current, row.Domain.RotationState)
	serving := get(t, env, fixtures.TrackingDomainServingID)
	assert.Equal(t, trackinghost.Retired, serving.RotationState)
	replacementGone := gone(t, env, fixtures.TrackingDomainReplacementID)
	assert.True(t, replacementGone)

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.UmbrellaOwnerRitaEmail}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].Subject, fixtures.TrackingDomainRetiredHost)
}

// Removing a host that served retires it, so the links sent on it keep working, and the
// replacement becomes current.
func TestRemovingTheServingCurrentRetiresItAndPromotesTheReplacement(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.UmbrellaID)

	err := module(t, env, nil, nil).Remove(t.Context(), s, fixtures.TrackingDomainServingID)
	require.NoError(t, err)

	serving := get(t, env, fixtures.TrackingDomainServingID)
	assert.Equal(t, trackinghost.Retired, serving.RotationState)
	replacement := get(t, env, fixtures.TrackingDomainReplacementID)
	assert.Equal(t, trackinghost.Current, replacement.RotationState)
	servingLog := logged(t, env, fixtures.TrackingDomainServingHost)
	assert.Empty(t, servingLog, "a retired host is still served")
	host, err := module(t, env, nil, nil).ServingHost(t.Context(), s)
	require.NoError(t, err)
	assert.Empty(t, host, "new mail uses the Instance's host until the replacement serves")
}

func TestRemovingAHostThatNeverServedDeletesIt(t *testing.T) {
	env := testhelper.Setup(t)

	err := module(t, env, nil, nil).Remove(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.TrackingDomainDNSVerifiedID)
	require.NoError(t, err)
	verifiedGone := gone(t, env, fixtures.TrackingDomainDNSVerifiedID)
	assert.True(t, verifiedGone)
}

func TestRemovingAReplacementOrARetiredHostDeletesIt(t *testing.T) {
	env := testhelper.Setup(t)
	m := module(t, env, nil, nil)
	s := scoped.New(env.DB, fixtures.UmbrellaID)

	require.NoError(t, m.Remove(t.Context(), s, fixtures.TrackingDomainReplacementID))
	require.NoError(t, m.Remove(t.Context(), s, fixtures.TrackingDomainRetiredID))

	replacementGone := gone(t, env, fixtures.TrackingDomainReplacementID)
	assert.True(t, replacementGone)
	retiredGone := gone(t, env, fixtures.TrackingDomainRetiredID)
	assert.True(t, retiredGone)
	retiredLog := logged(t, env, fixtures.TrackingDomainRetiredHost)
	assert.Equal(t, []trackinghost.ChangeState{trackinghost.Removed}, retiredLog)
	serving := get(t, env, fixtures.TrackingDomainServingID)
	assert.Equal(t, trackinghost.Current, serving.RotationState)
}

func TestRemovingAnotherWorkspacesHostIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)

	err := module(t, env, nil, nil).Remove(t.Context(), scoped.New(env.DB, fixtures.WayneID), fixtures.TrackingDomainServingID)
	require.ErrorIs(t, err, trackingdomains.ErrNotFound)
}

func TestListPutsCurrentThenReplacementThenRetired(t *testing.T) {
	env := testhelper.Setup(t)

	rows, err := module(t, env, nil, nil).List(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID))
	require.NoError(t, err)
	ids := lo.Map(rows, func(r trackingdomains.View, _ int) int64 { return r.Domain.ID })
	require.Equal(t, []int64{fixtures.TrackingDomainServingID, fixtures.TrackingDomainReplacementID, fixtures.TrackingDomainRetiredID}, ids)
	roles := lo.Map(rows, func(r trackingdomains.View, _ int) trackinghost.RotationState { return r.Domain.RotationState })
	assert.Equal(t, []trackinghost.RotationState{trackinghost.Current, trackinghost.Replacement, trackinghost.Retired}, roles)
}

func TestServingHostIsTheCurrentHostOnlyWhileItServes(t *testing.T) {
	env := testhelper.Setup(t)
	m := module(t, env, nil, nil)

	host, err := m.ServingHost(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID))
	require.NoError(t, err)
	assert.Equal(t, fixtures.TrackingDomainServingHost, host)

	host, err = m.ServingHost(t.Context(), scoped.New(env.DB, fixtures.InitechID))
	require.NoError(t, err)
	assert.Empty(t, host, "dns_verified does not serve")
}

// --- the check ---

func TestVerifyFindsTheCnameAndStopsAtDNSVerifiedWithoutAProbe(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)

	row, err := module(t, env, atEdge(fixtures.TrackingDomainAcmeHost), down).Verify(t.Context(), s, fixtures.TrackingDomainAcmeID)
	require.NoError(t, err)
	assert.Equal(t, trackinghost.DNSVerified, row.Domain.ServingState)
	assert.True(t, clock.Equal(*row.Domain.CheckedAt))
	assert.True(t, clock.Equal(*row.Domain.ServingStateChangedAt))
	assert.Nil(t, row.Domain.ServedAt)
	acmeLog := logged(t, env, fixtures.TrackingDomainAcmeHost)
	assert.Equal(t, []trackinghost.ChangeState{trackinghost.ChangedDNSVerified}, acmeLog)
}

func TestVerifyWithoutTheCnameStaysPending(t *testing.T) {
	env := testhelper.Setup(t)

	for name, zones := range map[string]map[string]mockdns.Zone{
		"missing": nil,
		"wrong":   {fixtures.TrackingDomainAcmeHost + ".": {CNAME: "elsewhere.example.net."}},
	} {
		t.Run(name, func(t *testing.T) {
			row, err := module(t, env, zones, answering{}).Verify(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.TrackingDomainAcmeID)
			require.NoError(t, err)
			assert.Equal(t, trackinghost.Pending, row.Domain.ServingState)
			assert.True(t, clock.Equal(*row.Domain.CheckedAt))
			assert.Nil(t, row.Domain.ServingStateChangedAt)
		})
	}
}

func TestAnAnsweringProbeMakesTheHostServingAndPublishesTheChange(t *testing.T) {
	env := testhelper.Setup(t)

	row, err := module(t, env, atEdge(fixtures.TrackingDomainDNSVerifiedHost), answering{}).
		Verify(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.TrackingDomainDNSVerifiedID)
	require.NoError(t, err)
	assert.Equal(t, trackinghost.Serving, row.Domain.ServingState)
	assert.True(t, clock.Equal(*row.Domain.ServedAt))

	changes := testhelper.Queued[*sendingevents.TrackingDomainChanged](t, env, sendingevents.NameTrackingDomainChanged)
	require.Equal(t, []int64{fixtures.TrackingDomainDNSVerifiedID}, changedDomains(changes))
	change := changes[0]
	assert.Equal(t, fixtures.TrackingDomainDNSVerifiedHost, change.Host)
	assert.EqualValues(t, fixtures.TrackingDomainDNSVerifiedID, change.TrackingDomainID)
	assert.Equal(t, "dns_verified", change.From)
	assert.Equal(t, "serving", change.To)
	assert.Empty(t, env.SystemMail.Messages(), "a promotion of the current host tells nobody")
}

func TestNoSuccessfulProbeNeverServes(t *testing.T) {
	cases := map[string]probeAnswer{
		"unreachable":  {err: errors.New("tls handshake failure")},
		"not ok":       {status: http.StatusNotFound, body: "nope"},
		"foreign body": {status: http.StatusOK, body: "parked"},
		"other host":   {status: http.StatusOK, body: trackingdomains.ProbeValue(secret, "t.other.test")},
	}
	for name, answer := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			row, err := module(t, env, atEdge(fixtures.TrackingDomainDNSVerifiedHost), answer).
				Verify(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.TrackingDomainDNSVerifiedID)
			require.NoError(t, err)
			assert.Equal(t, trackinghost.DNSVerified, row.Domain.ServingState)
			changes := env.QueuedEvents(t, sendingevents.NameTrackingDomainChanged)
			assert.Empty(t, changes)
		})
	}
}

// The current host that stops answering falls back a step and the Owners are told.
func TestAServingCurrentHostThatStopsAnsweringIsDemotedAndTheOwnersAreTold(t *testing.T) {
	env := testhelper.Setup(t)

	row, err := module(t, env, atEdge(fixtures.TrackingDomainServingHost), down).
		Verify(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainServingID)
	require.NoError(t, err)
	assert.Equal(t, trackinghost.DNSVerified, row.Domain.ServingState)

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.UmbrellaOwnerRitaEmail}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].Subject, fixtures.TrackingDomainServingHost)
}

func TestAResolverFailureChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	m := trackingdomains.New(env.Unscoped, env.Bus, trackingdomains.Config{
		Checker: &trackingdomains.Checker{
			Lookup: func(context.Context, string) (string, error) { return "", errors.New("servfail") },
			Target: edge,
		},
		Now: func() time.Time { return clock },
	})

	_, err := m.Verify(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.TrackingDomainDNSVerifiedID)
	require.ErrorContains(t, err, "servfail")
	row := get(t, env, fixtures.TrackingDomainDNSVerifiedID)
	assert.Equal(t, trackinghost.DNSVerified, row.ServingState)
	// The attempt is recorded, so the recheck takes the other hosts first.
	assert.True(t, clock.Equal(*row.CheckedAt))
}

// claimedBoth is a DNS zone in which the host is a CNAME to the edge and its ownership TXT names
// both Umbrella's row and Wayne's claim: the owner of the host published Wayne's token too.
func claimedBoth(host string) map[string]mockdns.Zone {
	zones := atEdge(host)
	zones[trackingdomains.OwnershipName(host)+"."] = mockdns.Zone{TXT: []string{
		"sphericon-tracking=fixture-" + host, "sphericon-tracking=fixture-wayne-claim",
	}}
	return zones
}

// withTXT is a DNS zone in which the host is a CNAME to the edge and its ownership TXT holds txt.
func withTXT(host string, txt mockdns.Zone) map[string]mockdns.Zone {
	zones := atEdge(host)
	zones[trackingdomains.OwnershipName(host)+"."] = txt
	return zones
}

// Umbrella holds t.umbrella.test; Wayne's claim on the same host cannot verify while Umbrella
// is verified, even when the host names both, and says why.
func TestASecondWorkspaceCannotVerifyAHeldHost(t *testing.T) {
	env := testhelper.Setup(t)

	row, err := module(t, env, claimedBoth(fixtures.TrackingDomainClaimHost), answering{}).
		Verify(t.Context(), scoped.New(env.DB, fixtures.WayneID), fixtures.TrackingDomainClaimID)
	require.NoError(t, err)
	assert.Equal(t, trackinghost.Pending, row.Domain.ServingState)
	require.NotNil(t, row.Domain.Reason)
	assert.Equal(t, trackinghost.HostTaken, *row.Domain.Reason)
	serving := get(t, env, fixtures.TrackingDomainServingID)
	assert.Nil(t, serving.Reason)

	// The reason goes with the next check that does not lose the host.
	row, err = module(t, env, nil, nil).Verify(t.Context(), scoped.New(env.DB, fixtures.WayneID), fixtures.TrackingDomainClaimID)
	require.NoError(t, err)
	assert.Nil(t, row.Domain.Reason)
}

// A replacement that reaches serving takes over: the current host is retired, and the Owners
// are told to keep its CNAME while its links matter.
func TestAReplacementThatServesTakesOverAndRetiresTheCurrentHost(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.UmbrellaID)
	m := module(t, env, atEdge(fixtures.TrackingDomainReplacementHost), answering{})

	row, err := m.Verify(t.Context(), s, fixtures.TrackingDomainReplacementID)
	require.NoError(t, err)
	assert.Equal(t, trackinghost.Current, row.Domain.RotationState)
	assert.Equal(t, trackinghost.Serving, row.Domain.ServingState)
	serving := get(t, env, fixtures.TrackingDomainServingID)
	assert.Equal(t, trackinghost.Retired, serving.RotationState)

	host, err := m.ServingHost(t.Context(), s)
	require.NoError(t, err)
	assert.Equal(t, fixtures.TrackingDomainReplacementHost, host)

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.UmbrellaOwnerRitaEmail}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].Subject, fixtures.TrackingDomainReplacementHost)
	assert.Contains(t, msgs[0].Text, fixtures.TrackingDomainServingHost)
}

// ADR 0173: the CNAME shows only that a host points at the Instance, which every Workspace's claim of
// it shares; the ownership TXT names the one the host is. Wayne's claim on a host whose TXT names
// Umbrella stays pending, and not as taken: the host is not Wayne's, whoever holds it.
func TestAClaimOnAHostWhoseTXTNamesAnotherWorkspaceStaysPending(t *testing.T) {
	env := testhelper.Setup(t)

	row, err := module(t, env, atEdge(fixtures.TrackingDomainClaimHost), answering{}).
		Verify(t.Context(), scoped.New(env.DB, fixtures.WayneID), fixtures.TrackingDomainClaimID)
	require.NoError(t, err)
	assert.Equal(t, trackinghost.Pending, row.Domain.ServingState)
	assert.Nil(t, row.Domain.Reason)

	owner, err := module(t, env, atEdge(fixtures.TrackingDomainClaimHost), answering{}).
		Verify(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainServingID)
	require.NoError(t, err)
	assert.Equal(t, trackinghost.Serving, owner.Domain.ServingState, "the Workspace the TXT names keeps it")
}

// A host the CNAME reaches without its ownership TXT, or with a TXT naming no row, is pending.
func TestAHostWithoutItsOwnershipTXTIsPending(t *testing.T) {
	host := fixtures.TrackingDomainAcmeHost
	for name, zones := range map[string]map[string]mockdns.Zone{
		"missing": {host + ".": {CNAME: edge + "."}},
		"another": withTXT(host, mockdns.Zone{TXT: []string{"sphericon-tracking=someone-else"}}),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			row, err := module(t, env, zones, answering{}).Verify(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.TrackingDomainAcmeID)
			require.NoError(t, err)
			assert.Equal(t, trackinghost.Pending, row.Domain.ServingState)
		})
	}
}

// The TXT is a standing condition: a host that changes hands, its TXT now naming Wayne, leaves
// Umbrella at its next check, and Wayne then verifies it.
func TestAHostThatChangesHandsLeavesTheEarlierWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	wayneOnly := withTXT(fixtures.TrackingDomainClaimHost, mockdns.Zone{TXT: []string{"sphericon-tracking=fixture-wayne-claim"}})

	err := module(t, env, wayneOnly, answering{}).Recheck(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainServingID)
	require.NoError(t, err)
	serving := get(t, env, fixtures.TrackingDomainServingID)
	assert.Equal(t, trackinghost.Pending, serving.ServingState)

	row, err := module(t, env, wayneOnly, answering{}).Verify(t.Context(), scoped.New(env.DB, fixtures.WayneID), fixtures.TrackingDomainClaimID)
	require.NoError(t, err)
	assert.Equal(t, trackinghost.Serving, row.Domain.ServingState)
	assert.Nil(t, row.Domain.Reason)
}

// A resolver failure on the TXT, as on the CNAME, changes nothing: a serving host stays serving.
func TestATXTResolverFailureChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	dns := dnstest.Resolver(t, atEdge(fixtures.TrackingDomainServingHost))
	m := trackingdomains.New(env.Unscoped, env.Bus, trackingdomains.Config{
		Checker: &trackingdomains.Checker{
			Lookup: dns.LookupCNAME,
			TXT:    func(context.Context, string) ([]string, error) { return nil, errors.New("servfail") },
			Target: edge,
			HTTP:   answering{},
			Secret: secret,
		},
		Now: func() time.Time { return clock },
	})

	_, err := m.Verify(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainServingID)
	require.ErrorContains(t, err, "servfail")
	serving := get(t, env, fixtures.TrackingDomainServingID)
	assert.Equal(t, trackinghost.Serving, serving.ServingState)
	assert.True(t, clock.Equal(*serving.CheckedAt))
}

// A retired host whose DNS does not answer stays, and the attempt is recorded.
func TestAResolverFailureOnARetiredHostRecordsTheAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	m := trackingdomains.New(env.Unscoped, env.Bus, trackingdomains.Config{
		Checker: &trackingdomains.Checker{
			Lookup: func(context.Context, string) (string, error) { return "", errors.New("servfail") },
			Target: edge,
		},
		Now: func() time.Time { return clock },
	})

	err := m.Recheck(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainRetiredID)

	require.ErrorContains(t, err, "servfail")
	row := get(t, env, fixtures.TrackingDomainRetiredID)
	assert.Equal(t, trackinghost.Retired, row.RotationState)
	assert.True(t, clock.Equal(*row.CheckedAt))
}

// A retired host whose TXT no longer names its Workspace goes, as one whose CNAME left does.
func TestARetiredHostWhoseTXTLeftGoes(t *testing.T) {
	env := testhelper.Setup(t)
	elsewhere := withTXT(fixtures.TrackingDomainRetiredHost, mockdns.Zone{TXT: []string{"sphericon-tracking=someone-else"}})

	err := module(t, env, elsewhere, down).Recheck(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainRetiredID)
	require.NoError(t, err)

	retiredGone := gone(t, env, fixtures.TrackingDomainRetiredID)
	assert.True(t, retiredGone)
}

// A retired host stays while its CNAME reaches the edge, whatever the probe says.
func TestARetiredHostStaysWhileItsCnameReachesTheEdge(t *testing.T) {
	env := testhelper.Setup(t)

	err := module(t, env, atEdge(fixtures.TrackingDomainRetiredHost), down).Recheck(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainRetiredID)
	require.NoError(t, err)

	row := get(t, env, fixtures.TrackingDomainRetiredID)
	assert.Equal(t, trackinghost.Retired, row.RotationState)
	assert.Equal(t, trackinghost.Serving, row.ServingState)
	assert.True(t, clock.Equal(*row.CheckedAt))
	assert.Empty(t, env.SystemMail.Messages())
}

// A retired host whose CNAME left goes: the edge tears it down and the Owners are told.
func TestARetiredHostWhoseCnameLeftGoes(t *testing.T) {
	env := testhelper.Setup(t)

	err := module(t, env, nil, answering{}).Recheck(t.Context(), scoped.New(env.DB, fixtures.UmbrellaID), fixtures.TrackingDomainRetiredID)
	require.NoError(t, err)

	retiredGone := gone(t, env, fixtures.TrackingDomainRetiredID)
	assert.True(t, retiredGone)
	retiredLog := logged(t, env, fixtures.TrackingDomainRetiredHost)
	assert.Equal(t, []trackinghost.ChangeState{trackinghost.Removed}, retiredLog)
	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.UmbrellaOwnerRitaEmail}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].Subject, fixtures.TrackingDomainRetiredHost)
}

func TestDueIsEveryVerifiedHostInAnyRole(t *testing.T) {
	env := testhelper.Setup(t)

	// The limit takes every domain the fixtures hold, so only the selection decides.
	all, err := env.Unscoped.TrackingDomain.Query().Count(t.Context())
	require.NoError(t, err)
	due, err := module(t, env, nil, nil).Due(t.Context(), all)
	require.NoError(t, err)
	ids := lo.Map(due, func(d *ent.TrackingDomain, _ int) int64 { return d.ID })
	assert.Contains(t, ids, int64(fixtures.TrackingDomainServingID))
	assert.Contains(t, ids, int64(fixtures.TrackingDomainDNSVerifiedID))
	assert.Contains(t, ids, int64(fixtures.TrackingDomainRetiredID))
	assert.NotContains(t, ids, int64(fixtures.TrackingDomainReplacementID))
	assert.NotContains(t, ids, int64(fixtures.TrackingDomainClaimID))
}

// A tick takes the hosts checked longest ago: of the five verified hosts, the four checked a day ago
// come before Brightpath's, checked an hour ago.
func TestDueTakesTheLeastRecentlyCheckedHostsFirst(t *testing.T) {
	env := testhelper.Setup(t)

	due, err := module(t, env, nil, nil).Due(t.Context(), 4)
	require.NoError(t, err)
	ids := lo.Map(due, func(d *ent.TrackingDomain, _ int) int64 { return d.ID })
	assert.ElementsMatch(t, []int64{
		fixtures.TrackingDomainGlobexID, fixtures.TrackingDomainServingID,
		fixtures.TrackingDomainRetiredID, fixtures.TrackingDomainDNSVerifiedID,
	}, ids)
}

// The lifecycle lists six edges: each of the three states moves to both others, and the check
// takes every one of them from what DNS and the probe answer.
func TestEveryEdgeOfTheStateLifecycle(t *testing.T) {
	const (
		pending  = trackinghost.Pending
		verified = trackinghost.DNSVerified
		serving  = trackinghost.Serving
	)
	type row struct {
		ws   int64
		id   int64
		host string
	}
	acme := row{fixtures.AcmeID, fixtures.TrackingDomainAcmeID, fixtures.TrackingDomainAcmeHost}
	initech := row{fixtures.InitechID, fixtures.TrackingDomainDNSVerifiedID, fixtures.TrackingDomainDNSVerifiedHost}
	umbrella := row{fixtures.UmbrellaID, fixtures.TrackingDomainServingID, fixtures.TrackingDomainServingHost}
	cases := []struct {
		name     string
		row      row
		zones    map[string]mockdns.Zone
		probe    trackingdomains.Doer
		from, to trackinghost.ServingState
	}{
		{"pending to dns_verified", acme, atEdge(acme.host), down, pending, verified},
		{"pending to serving", acme, atEdge(acme.host), answering{}, pending, serving},
		{"dns_verified to pending", initech, nil, down, verified, pending},
		{"dns_verified to serving", initech, atEdge(initech.host), answering{}, verified, serving},
		{"serving to pending", umbrella, nil, down, serving, pending},
		{"serving to dns_verified", umbrella, atEdge(umbrella.host), down, serving, verified},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.Setup(t)

			got, err := module(t, env, c.zones, c.probe).Verify(t.Context(), scoped.New(env.DB, c.row.ws), c.row.id)
			require.NoError(t, err)
			assert.Equal(t, c.to, got.Domain.ServingState)
			assert.True(t, clock.Equal(*got.Domain.ServingStateChangedAt))

			changes := testhelper.Queued[*sendingevents.TrackingDomainChanged](t, env, sendingevents.NameTrackingDomainChanged)
			require.Equal(t, []int64{c.row.id}, changedDomains(changes))
			assert.Equal(t, string(c.from), changes[0].From)
			assert.Equal(t, string(c.to), changes[0].To)
		})
	}
}

// --- the Instance-wide host index (ADR 0038) ---

// hostWorkspace is the Workspace a host is served for.
func hostWorkspace(t *testing.T, m *trackingdomains.Module, host string) int64 {
	t.Helper()
	ws, err := m.HostWorkspace(t.Context(), host)
	require.NoError(t, err)
	return ws
}

// assertNotServed checks that host is served for no Workspace.
func assertNotServed(t *testing.T, m *trackingdomains.Module, host, why string) {
	t.Helper()
	_, err := m.HostWorkspace(t.Context(), host)
	require.ErrorIs(t, err, trackingdomains.ErrHostNotServed, why)
}

// A host is served once its DNS is verified, in any role (a retired one still serves what was sent
// on it), and only while its Workspace is live.
func TestAHostIsServedForItsWorkspaceOnceItsDNSIsVerified(t *testing.T) {
	env := testhelper.Setup(t)
	m := trackingdomains.New(env.Unscoped, env.Bus, trackingdomains.Config{Now: time.Now})

	serving := hostWorkspace(t, m, fixtures.TrackingDomainServingHost)
	assert.Equal(t, int64(fixtures.UmbrellaID), serving)
	retired := hostWorkspace(t, m, fixtures.TrackingDomainRetiredHost)
	assert.Equal(t, int64(fixtures.UmbrellaID), retired)
	verified := hostWorkspace(t, m, fixtures.TrackingDomainDNSVerifiedHost)
	assert.Equal(t, int64(fixtures.InitechID), verified)
	unnormalized := hostWorkspace(t, m, strings.ToUpper(fixtures.TrackingDomainServingHost)+".")
	assert.Equal(t, int64(fixtures.UmbrellaID), unnormalized)

	assertNotServed(t, m, fixtures.TrackingDomainReplacementHost, "a pending host")
	assertNotServed(t, m, "t.unknown.example", "an unknown host")
	assertNotServed(t, m, "", "no host")
	assertNotServed(t, m, fixtures.TrackingDomainDoomedServingHost, "the host of a deleted Workspace")
}

// A read carries the records its owner publishes: the CNAME to the edge and the ownership TXT.
func TestAReadCarriesTheRecordsToPublish(t *testing.T) {
	env := testhelper.Setup(t)

	view, err := module(t, env, nil, nil).Get(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.TrackingDomainAcmeID)
	require.NoError(t, err)

	assert.Equal(t, trackingdomains.Record{Host: fixtures.TrackingDomainAcmeHost, Target: edge}, view.Record)
	assert.Equal(t, trackingdomains.OwnershipName(fixtures.TrackingDomainAcmeHost), view.OwnershipRecord.Host)
	assert.Equal(t, "sphericon-tracking=fixture-"+fixtures.TrackingDomainAcmeHost, view.OwnershipRecord.Value)
}
