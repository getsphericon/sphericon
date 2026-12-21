package server_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A domain error of the Broadcasts and Templates modules reads the same on the site and on the
// external API: both render the module's own message, and none shows a package prefix. The
// refusal is the surface's problem, whose detail problemDetail reads.

func TestBroadcastRefusalsReadTheSameOnBothSurfaces(t *testing.T) {
	const missing = 99999
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	site := func(id int64) siteapi.EntityId { return testhelper.EID[siteapi.EntityId](id) }
	ext := func(id int64) externalapi.EntityId { return testhelper.EID[externalapi.EntityId](id) }
	at := time.Now().Add(time.Hour)

	cases := []struct {
		name string
		want string
		site func(c *siteapi.Client) error
		ext  func(c *externalapi.Client) error
	}{
		{
			name: "not found", want: "broadcast not found",
			site: func(c *siteapi.Client) error {
				_, err := c.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: ws, BroadcastId: site(missing)})
				return err
			},
			ext: func(c *externalapi.Client) error {
				_, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastId: ext(missing)})
				return err
			},
		},
		{
			name: "not a draft", want: "only draft broadcasts can be changed",
			site: func(c *siteapi.Client) error {
				in := testhelper.SiteEmailEdit(t.Context(), t, c, fixtures.AcmeID, fixtures.BroadcastSentID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
					in.Name = "x"
				})
				// test writes: the site edit of the sent broadcast is refused with "only draft broadcasts can be changed"
				_, err := c.SiteEmailBroadcastsUpdate(t.Context(), in, siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: ws, BroadcastId: site(fixtures.BroadcastSentID)})
				return err
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API edit of the sent broadcast is refused with "only draft broadcasts can be changed"
				_, err := testhelper.UpdateEmailBroadcast(t.Context(), c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("x")},
					externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(1)), BroadcastId: ext(fixtures.BroadcastSentID)})
				return err
			},
		},
		{
			name: "not sendable", want: "only draft or scheduled broadcasts can be sent or scheduled",
			site: func(c *siteapi.Client) error {
				// test writes: the site schedule of the sent broadcast is refused with "only draft or scheduled broadcasts can be sent or scheduled"
				_, err := c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(at)},
					siteapi.SiteBroadcastsScheduleParams{WorkspaceId: ws, BroadcastId: site(fixtures.BroadcastSentID)})
				return err
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API schedule of the sent broadcast is refused with "only draft or scheduled broadcasts can be sent or scheduled"
				_, err := c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(at)},
					externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(1)), BroadcastId: ext(fixtures.BroadcastSentID)})
				return err
			},
		},
		{
			name: "not archivable", want: "a scheduled or sending broadcast cannot be archived",
			site: func(c *siteapi.Client) error {
				// test writes: the site archive of the scheduled broadcast is refused with "a scheduled or sending broadcast cannot be archived"
				_, err := c.SiteBroadcastsArchive(t.Context(), siteapi.SiteBroadcastsArchiveParams{WorkspaceId: ws, BroadcastId: site(fixtures.BroadcastScheduledID)})
				return err
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API archive of the scheduled broadcast is refused with "a scheduled or sending broadcast cannot be archived"
				_, err := c.BroadcastsArchive(t.Context(), externalapi.BroadcastsArchiveParams{BroadcastId: ext(fixtures.BroadcastScheduledID)})
				return err
			},
		},
		{
			name: "blank name", want: "name must not be empty",
			site: func(c *siteapi.Client) error {
				// test writes: the site create of a broadcast with a blank name is refused with "name must not be empty"
				_, err := c.SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{Name: " ", Content: testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}), SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID))},
					siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: ws})
				return err
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API create of a broadcast with a blank name is refused with "name must not be empty"
				_, err := testhelper.CreateEmailBroadcast(t.Context(), c, &externalapi.CreateEmailBroadcastInput{Name: " ", Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{}), SegmentId: externalapi.NewOptEntityId(testhelper.EID[externalapi.EntityId](fixtures.SegmentAllContactsAcmeID))})
				return err
			},
		},
		{
			name: "unknown segment", want: "segment not found",
			site: func(c *siteapi.Client) error {
				// test writes: the site create of a broadcast with an unknown segment is refused with "segment not found"
				_, err := c.SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{
					Name:      "x",
					Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}),
					SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](missing)),
				}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: ws})
				return err
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API set of an unknown segment on a broadcast is refused with "segment not found"
				_, err := c.BroadcastsSetSegment(t.Context(), &externalapi.SetBroadcastSegmentInput{SegmentId: testhelper.EID[externalapi.EntityId](missing)},
					externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(1)), BroadcastId: ext(fixtures.BroadcastDraftID)})
				return err
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			err := tc.site(env.SiteActor(t, fixtures.OwnerJohnEmail))
			siteDetail := problemDetail(t, err)
			assert.Equal(t, tc.want, siteDetail, "site")
			err = tc.ext(env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend))
			extDetail := problemDetail(t, err)
			assert.Equal(t, tc.want, extDetail, "external")
		})
	}
}

// The site names the Integration of a Broadcast; the external API has no field for it.
func TestBroadcastUnknownIntegrationReadsWithoutAPrefix(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the create of a broadcast with an unknown integration is refused with "integration not found"
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{
		Name:          "x",
		Content:       testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}),
		IntegrationId: siteapi.NewOptNilEntityId(testhelper.EID[siteapi.EntityId](99999)),
		SegmentId:     siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	detail := problemDetail(t, err)
	assert.Equal(t, "integration not found", detail)
}

// The site has no way to unschedule a Broadcast, so only the external API can refuse it.
func TestBroadcastNotScheduledReadsWithoutAPrefix(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the unschedule of a draft is refused with "only scheduled broadcasts can be unscheduled"
	_, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend).BroadcastsUnschedule(t.Context(),
		externalapi.BroadcastsUnscheduleParams{BroadcastId: testhelper.EID[externalapi.EntityId](fixtures.BroadcastDraftID)})
	detail := problemDetail(t, err)
	assert.Equal(t, "only scheduled broadcasts can be unscheduled", detail)
}

// A Cancel of a Broadcast that is not sending reads the same on both surfaces (ADR 0150).
func TestBroadcastNotSendingReadsTheSameOnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the site cancel of a draft is refused with "only a sending broadcast can be cancelled"
	_, siteErr := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsCancel(t.Context(),
		siteapi.SiteBroadcastsCancelParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftID)})
	// test writes: the API cancel of a draft is refused with "only a sending broadcast can be cancelled"
	_, apiErr := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite).BroadcastsCancel(t.Context(),
		externalapi.BroadcastsCancelParams{BroadcastId: testhelper.EID[externalapi.EntityId](fixtures.BroadcastDraftID)})

	siteDetail := problemDetail(t, siteErr)
	assert.Equal(t, "only a sending broadcast can be cancelled", siteDetail)
	apiDetail := problemDetail(t, apiErr)
	assert.Equal(t, "only a sending broadcast can be cancelled", apiDetail)
}

func TestTemplateRefusalsReadTheSameOnBothSurfaces(t *testing.T) {
	const missing = 99999
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	cases := []struct {
		name string
		want string
		site func(c *siteapi.Client) error
		ext  func(c *externalapi.Client) error
	}{
		{
			name: "not found", want: "template not found",
			site: func(c *siteapi.Client) error {
				_, err := c.SiteTemplatesGet(t.Context(), siteapi.SiteTemplatesGetParams{WorkspaceId: ws, TemplateId: testhelper.EID[siteapi.EntityId](missing)})
				return err
			},
			ext: func(c *externalapi.Client) error {
				_, err := c.TemplatesGet(t.Context(), externalapi.TemplatesGetParams{TemplateId: testhelper.EID[externalapi.EntityId](missing)})
				return err
			},
		},
		{
			name: "blank name", want: "name must not be empty",
			site: func(c *siteapi.Client) error {
				// test writes: the site create of a template with a blank name is refused with "name must not be empty"
				_, err := c.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{Purpose: siteapi.TemplatePurposeMarketing, Name: ""},
					siteapi.SiteTemplatesCreateParams{WorkspaceId: ws})
				return err
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API create of a template with a blank name is refused with "name must not be empty"
				_, err := c.TemplatesCreate(t.Context(), &externalapi.CreateTemplateInput{Purpose: externalapi.TemplatePurposeMarketing, Name: ""}, externalapi.TemplatesCreateParams{})
				return err
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			err := tc.site(env.SiteActor(t, fixtures.OwnerJohnEmail))
			siteDetail := problemDetail(t, err)
			assert.Equal(t, tc.want, siteDetail, "site")
			err = tc.ext(env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite))
			extDetail := problemDetail(t, err)
			assert.Equal(t, tc.want, extDetail, "external")
		})
	}
}

// An invalid document is refused with the reason the check gives at the field's path, which both
// surfaces show.
func TestInvalidContentReadsTheSameOnBothSurfaces(t *testing.T) {
	t.Run("a Template's document of Email blocks", func(t *testing.T) {
		env := testhelper.Setup(t)
		site := env.SiteActor(t, fixtures.OwnerJohnEmail)
		ext := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
		const bad = `[{"type":"heading","props":{"level":4}}]`

		// test writes: the site create of a template with a level-4 heading is refused with the error at /doc/0/props/level
		_, siteErr := site.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{
			Purpose: siteapi.TemplatePurposeMarketing,
			Name:    "x", Doc: testhelper.SiteBlocks(t, bad),
		}, siteapi.SiteTemplatesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		// test writes: the API create of a template with a level-4 heading is refused with the error at /doc/0/props/level, as on the site
		_, extErr := ext.TemplatesCreate(t.Context(), &externalapi.CreateTemplateInput{
			Purpose: externalapi.TemplatePurposeMarketing,
			Name:    "x", Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, bad),
		}, externalapi.TemplatesCreateParams{})

		want, wantDetail := problemErrors(t, siteErr), problemDetail(t, siteErr)
		assert.Contains(t, want, "/doc/0/props/level")
		extErrors, extDetail := problemErrors(t, extErr), problemDetail(t, extErr)
		assert.Equal(t, wantDetail, extDetail)
		assert.Equal(t, want, extErrors)
	})
	t.Run("a Broadcast's document of Email blocks", testInvalidBroadcastContentReadsTheSameOnBothSurfaces)
}

func testInvalidBroadcastContentReadsTheSameOnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ext := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite, apitokens.ScopeBroadcastsWrite)
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	const bad = `[{"type":"heading","props":{"level":4}}]`

	// test writes: the site create of a broadcast with a level-4 heading is refused with the error at /content/doc/0/props/level
	_, err1 := site.SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "x",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, bad)}),
		SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: ws})
	// test writes: the API create of a broadcast with a level-4 heading is refused with the error at /content/doc/0/props/level, as on the site
	_, err2 := testhelper.CreateEmailBroadcast(t.Context(), ext, &externalapi.CreateEmailBroadcastInput{
		Name:      "x",
		Content:   testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, bad)}),
		SegmentId: externalapi.NewOptEntityId(testhelper.EID[externalapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
	})

	want, wantDetail := problemErrors(t, err1), problemDetail(t, err1)
	assert.Contains(t, want, "/content/doc/0/props/level")
	extErrors, extDetail := problemErrors(t, err2), problemDetail(t, err2)
	assert.Equal(t, wantDetail, extDetail)
	assert.Equal(t, want, extErrors)
}
