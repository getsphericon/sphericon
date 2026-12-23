package messagetoken_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// recipient is the Contact the tests' Link identity tokens name.
var recipient = messagetoken.LinkIdentity{WorkspaceID: 1, ContactID: 9007199254740993}

func TestALinkIdentityTokenNamesItsContactForSevenDaysFromTheSend(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	tr := messagetoken.New(testCipher(t), forgeSecret, "https://app.test", func() time.Time { return now })

	fresh, err := tr.LinkIdentityToken(recipient, now.Add(-6*24*time.Hour))
	require.NoError(t, err)
	got, err := tr.DecodeLinkIdentity(fresh)
	require.NoError(t, err)
	assert.Equal(t, recipient, got)

	stale, err := tr.LinkIdentityToken(recipient, now.Add(-8*24*time.Hour))
	require.NoError(t, err)
	_, err = tr.DecodeLinkIdentity(stale)
	assert.ErrorIs(t, err, jwt.ErrTokenExpired)
}

// An unsubscribe or a confirmation link names a Contact too, and the unsubscribe one never
// expires: neither is read as a Link identity token (ADR 0160).
func TestNoOtherLinkTokenOfTheContactIsALinkIdentityToken(t *testing.T) {
	tr := newTracker(t)
	unsub, err := tr.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: "a@b.com",
		WorkspaceID: recipient.WorkspaceID, ContactID: recipient.ContactID,
	})
	require.NoError(t, err)
	confirm, err := tr.ConfirmURL(linktarget.Confirmation{Destination: "a@b.com", WorkspaceID: recipient.WorkspaceID, ContactID: recipient.ContactID})
	require.NoError(t, err)

	for name, token := range map[string]string{
		"unsubscribe":  unsub[len("https://app.test/e/u/"):],
		"confirmation": confirm[len("https://app.test/e/confirm/"):],
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tr.DecodeLinkIdentity(token)
			assert.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
		})
	}
}

// linkIdentityClaims are the claims of a valid Link identity token with k set to v, or left out
// when v is nil.
func linkIdentityClaims(k string, v any) jwt.MapClaims {
	c := jwt.MapClaims{
		"aud": "link-identity", "ws": strconv.FormatInt(1, 10), "cid": strconv.FormatInt(2, 10),
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	if v == nil {
		delete(c, k)
		return c
	}
	c[k] = v
	return c
}

func TestDecodeLinkIdentityRejectsMalformedClaims(t *testing.T) {
	tr := newTracker(t)
	with := linkIdentityClaims

	got, err := tr.DecodeLinkIdentity(signed(t, with("aud", "link-identity")))
	require.NoError(t, err)
	assert.Equal(t, messagetoken.LinkIdentity{WorkspaceID: 1, ContactID: 2}, got)

	for name, c := range map[string]struct {
		claims jwt.MapClaims
		want   string
	}{
		"missing aud": {with("aud", nil), "aud claim is required"},
		"other aud":   {with("aud", "unsubscribe"), "invalid audience"},
		"missing exp": {with("exp", nil), "exp claim is required"},
		"missing ws":  {with("ws", nil), "missing ws or cid claim"},
		"missing cid": {with("cid", nil), "missing ws or cid claim"},
		"bad cid":     {with("cid", "x"), "Claims.cid of type int64"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tr.DecodeLinkIdentity(signed(t, c.claims))
			assert.ErrorContains(t, err, c.want)
		})
	}
	_, err = messagetoken.New(testCipher(t), "other-secret", "https://app.test", time.Now).DecodeLinkIdentity(signed(t, with("aud", "link-identity")))
	assert.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid)
}
