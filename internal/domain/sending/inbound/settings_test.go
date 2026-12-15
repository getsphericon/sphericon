package inbound_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

func TestASecretASaveLeavesIsKeptOrRotated(t *testing.T) {
	stored := inbound.Secret{Current: "old", Retiring: "older"}

	assert.Equal(t, stored, inbound.NewSecret("").Over(stored), "blank keeps the saved secret and the one retiring")
	assert.Equal(t, stored, inbound.NewSecret("old").Over(stored), "the saved value again changes nothing")
	assert.Equal(t, inbound.Secret{Current: "new", Retiring: "old"}, inbound.NewSecret("new").Over(stored), "a new value rotates it")
	assert.Equal(t, inbound.NewSecret("first"), inbound.NewSecret("first").Over(inbound.Secret{}), "nothing is saved yet")
	assert.Equal(t, []string{"new", "old"}, inbound.Secret{Current: "new", Retiring: "old"}.Accepted())
	assert.Equal(t, inbound.NewSecret("new"), inbound.Secret{Current: "new", Retiring: "old"}.Retired())
}

func TestSettingsOfAnotherAdapterOrFormCarryNoSecretOver(t *testing.T) {
	stored := inbound.PostmarkSettings{User: "u", Secret: inbound.NewSecret("pw")}
	ses := inbound.SESSettings{Form: inbound.SESEventPublishingForm{User: "u", Secret: inbound.NewSecret("pw")}}

	same := inbound.Over(inbound.PostmarkSettings{User: "u"}, stored)
	other := inbound.Over(inbound.SESSettings{Form: inbound.SESEventPublishingForm{User: "u"}}, stored)
	sameForm := inbound.Over(inbound.SESSettings{Form: inbound.SESEventPublishingForm{User: "v"}}, ses)
	otherForm := inbound.Over(inbound.SESSettings{Form: inbound.SESSNSForm{Topic: "arn:aws:sns:eu-west-1:1:t"}}, ses)

	assert.Equal(t, stored, same)
	assert.Equal(t, inbound.SESSettings{Form: inbound.SESEventPublishingForm{User: "u"}}, other, "a secret of one adapter is not valid for another")
	assert.Equal(t, inbound.SESSettings{Form: inbound.SESEventPublishingForm{User: "v", Secret: inbound.NewSecret("pw")}}, sameForm)
	assert.Equal(t, inbound.SESSettings{Form: inbound.SESSNSForm{Topic: "arn:aws:sns:eu-west-1:1:t"}}, otherForm)
	assert.Equal(t, inbound.SESSettings{Form: inbound.SESEventPublishingForm{User: "u"}},
		inbound.Over(inbound.SESSettings{Form: inbound.SESEventPublishingForm{User: "u"}}, nil))
}

func TestSettingsSayWhatTheSchemaCannotSee(t *testing.T) {
	assert.Equal(t, []inbound.Issue{{Field: "secret", Kind: inbound.IssueRequired}}, inbound.PostmarkSettings{User: "u"}.Issues())
	assert.Equal(t, []inbound.Issue{{Field: "signingKey", Kind: inbound.IssueRequired}}, inbound.MailgunSettings{}.Issues())
	assert.Equal(t, []inbound.Issue{{Field: "authToken", Kind: inbound.IssueRequired}}, inbound.TwilioSettings{}.Issues())
	assert.Equal(t, []inbound.Issue{{Field: "form.secret", Kind: inbound.IssueRequired}},
		inbound.SESSettings{Form: inbound.SESEventPublishingForm{User: "u"}}.Issues())
	assert.Empty(t, inbound.SESSettings{Form: inbound.SESSNSForm{Topic: "arn:aws:sns:eu-west-1:1:t"}}.Issues())
	assert.Empty(t, inbound.TelegramSettings{}.Issues())

	assert.Equal(t, []inbound.Issue{{Field: "secret", Kind: inbound.IssueInvalid, Detail: "is not a whsec_ signing secret"}},
		inbound.GenericSettings{Secret: inbound.NewSecret("not-a-whsec")}.Issues())
}

func TestRedactedSettingsHoldNoSecret(t *testing.T) {
	s := inbound.GenericSettings{Secret: inbound.Secret{Current: "a", Retiring: "b"}, Reports: []inbound.Report{inbound.ReportDelivery}}

	redacted, ok := inbound.Redacted(s).(inbound.GenericSettings)

	require.True(t, ok)
	assert.Equal(t, inbound.GenericSettings{Reports: []inbound.Report{inbound.ReportDelivery}}, redacted)
	assert.Equal(t, []inbound.NamedSecret{{Name: inbound.SecretNameSecret, Secret: s.Secret}}, inbound.SecretsOf(s), "the secrets stay readable from the settings as they were")
	assert.Equal(t, inbound.GenericSettings{Secret: inbound.NewSecret("a"), Reports: s.Reports}, inbound.Retired(s))
}

func TestGenericReportsNameEachKindOnce(t *testing.T) {
	secret := inbound.NewSecret("whsec_c3BoZXJpY29uLXRlc3Qtc2VjcmV0LUEwMTIzNDU2Nzg5")

	assert.Empty(t, inbound.GenericSettings{Secret: secret, Reports: []inbound.Report{inbound.ReportComplaint, inbound.ReportDelivery}}.Issues())
	assert.Empty(t, inbound.GenericSettings{Secret: secret}.Issues(), "none is a declaration too")
	fields := lo.Map(inbound.GenericSettings{Secret: secret, Reports: []inbound.Report{inbound.ReportComplaint, inbound.ReportComplaint}}.Issues(),
		func(is inbound.Issue, _ int) string { return is.Field })
	assert.Equal(t, []string{"reports"}, fields)
}

func TestStoredSettingsAreDecodedStrictlyWithTheirForm(t *testing.T) {
	sns, eventPublishing := inboundadapter.SNS, inboundadapter.EventPublishing

	got, err := inbound.Decode(inboundadapter.SES, &sns, []byte(`{"topic":"arn:aws:sns:eu-west-1:1:t"}`))
	require.NoError(t, err)
	assert.Equal(t, inbound.SESSettings{Form: inbound.SESSNSForm{Topic: "arn:aws:sns:eu-west-1:1:t"}}, got)

	_, err = inbound.Decode(inboundadapter.SES, &eventPublishing, []byte(`{"topic":"arn:aws:sns:eu-west-1:1:t"}`))
	require.Error(t, err, "a field of the other form is refused, not dropped")
	_, err = inbound.Decode(inboundadapter.SES, nil, []byte(`{}`))
	require.Error(t, err, "an SES Integration stores its form")
	_, err = inbound.Decode(inboundadapter.Postmark, nil, []byte(`{"user":"u","token":"x"}`))
	require.Error(t, err, "a field the settings do not have is refused, not dropped")
}
