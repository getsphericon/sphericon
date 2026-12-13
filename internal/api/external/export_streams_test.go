package external_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/insights/exportstream"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// exportPage is one answer of an Export stream as a consumer sees it: the header, the lines.
type exportPage struct {
	cursor string
	rows   []map[string]any
}

// pageThrough reads a stream in pages of limit until a page comes back empty (or maxPages have
// been read) and returns every row id in the order served, with the cursor the last page left.
func pageThrough(read func(cursor string, limit int32) exportPage, limit int32, maxPages int) (seen []int64, last string) {
	cursor := ""
	for range maxPages {
		page := read(cursor, limit)
		if len(page.rows) == 0 {
			break
		}
		seen = append(seen, page.ids()...)
		cursor = page.cursor
	}
	return seen, cursor
}

func (p exportPage) ids() []int64 {
	return lo.Map(p.rows, func(r map[string]any, _ int) int64 {
		id, err := strconv.ParseInt(r["id"].(string), 10, 64)
		if err != nil {
			panic(err)
		}
		return id
	})
}

func (p exportPage) row(id int64) map[string]any {
	for _, r := range p.rows {
		if r["id"] == strconv.FormatInt(id, 10) {
			return r
		}
	}
	return nil
}

// exportParams are the query parameters of one read; zero values are left unset.
type exportParams struct {
	cursor string
	limit  int32
}

func (p exportParams) optCursor() externalapi.OptString {
	if p.cursor == "" {
		return externalapi.OptString{}
	}
	return externalapi.NewOptString(p.cursor)
}

func (p exportParams) optLimit() externalapi.OptInt32 {
	if p.limit <= 0 {
		return externalapi.OptInt32{}
	}
	return externalapi.NewOptInt32(p.limit)
}

// exportStream is one Export stream as the tests drive it: the TypeSpec row schema its lines
// are checked against, the Workspace whose fixtures give it rows, and one call of its
// operation that answers the body and next cursor of the 200, or the error it was refused with.
type exportStream struct {
	name        string
	schema      string
	workspaceID int64
	call        func(ctx context.Context, c *externalapi.Client, p exportParams) (body io.Reader, next string, err error)
}

var (
	eventsStream = exportStream{"events", exportstream.EventsSchema, fixtures.InitechID,
		func(ctx context.Context, c *externalapi.Client, p exportParams) (io.Reader, string, error) {
			res, err := c.ExportEvents(ctx, externalapi.ExportEventsParams{Cursor: p.optCursor(), Limit: p.optLimit()})
			if err != nil {
				return nil, "", err
			}
			return res.Response, res.XNextCursor, nil
		}}
	messagesStream = exportStream{"messages", exportstream.MessagesSchema, fixtures.InitechID,
		func(ctx context.Context, c *externalapi.Client, p exportParams) (io.Reader, string, error) {
			res, err := c.ExportMessages(ctx, externalapi.ExportMessagesParams{Cursor: p.optCursor(), Limit: p.optLimit()})
			if err != nil {
				return nil, "", err
			}
			return res.Response, res.XNextCursor, nil
		}}
	contactsStream = exportStream{"contacts", exportstream.ContactsSchema, fixtures.InitechID,
		func(ctx context.Context, c *externalapi.Client, p exportParams) (io.Reader, string, error) {
			res, err := c.ExportContacts(ctx, externalapi.ExportContactsParams{Cursor: p.optCursor(), Limit: p.optLimit()})
			if err != nil {
				return nil, "", err
			}
			return res.Response, res.XNextCursor, nil
		}}
	auditStream = exportStream{"audit", exportstream.AuditSchema, fixtures.GlobexID,
		func(ctx context.Context, c *externalapi.Client, p exportParams) (io.Reader, string, error) {
			res, err := c.ExportAudit(ctx, externalapi.ExportAuditParams{Cursor: p.optCursor(), Limit: p.optLimit()})
			if err != nil {
				return nil, "", err
			}
			return res.Response, res.XNextCursor, nil
		}}
	erasuresStream = exportStream{"erasures", exportstream.ErasuresSchema, fixtures.AcmeID,
		func(ctx context.Context, c *externalapi.Client, p exportParams) (io.Reader, string, error) {
			res, err := c.ExportErasures(ctx, externalapi.ExportErasuresParams{Cursor: p.optCursor(), Limit: p.optLimit()})
			if err != nil {
				return nil, "", err
			}
			return res.Response, res.XNextCursor, nil
		}}

	allExportStreams = []exportStream{eventsStream, messagesStream, contactsStream, auditStream, erasuresStream}
)

// readExportStream reads one page of a stream, requires the 200, and checks every line against the
// TypeSpec row schema, so a stream that drifts from its contract fails every test here.
func readExportStream(t *testing.T, c *externalapi.Client, stream exportStream, cursor string, limit int32) exportPage {
	t.Helper()
	body, next, err := stream.call(t.Context(), c, exportParams{cursor: cursor, limit: limit})
	require.NoErrorf(t, err, "%s", stream.name)
	raw, err := io.ReadAll(body)
	require.NoError(t, err)

	page := exportPage{cursor: next}
	for line := range bytes.SplitSeq(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		require.NoError(t, exportstream.ValidateRow(stream.schema, line), string(line))
		var row map[string]any
		require.NoError(t, json.Unmarshal(line, &row))
		page.rows = append(page.rows, row)
	}
	return page
}

func readExportEvents(t *testing.T, c *externalapi.Client, cursor string, limit int32) exportPage {
	t.Helper()
	return readExportStream(t, c, eventsStream, cursor, limit)
}

func exportClient(t *testing.T, env *testhelper.TestEnv, workspaceID int64) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeExportRead))
}

func TestExportEventsReadsTheWholeHistoryFromAnEmptyCursor(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.InitechID)

	page := readExportEvents(t, c, "", 0)

	require.NotEmpty(t, page.rows)
	require.NotEmpty(t, page.cursor)
	custom := page.row(fixtures.EventErasableCustomID)
	require.NotNil(t, custom)
	assert.Equal(t, fixtures.EventErasableCustomAction, custom["action"])
	assert.Equal(t, fixtures.ContactErasableEmail, custom["email"])
	anonymous := page.row(fixtures.EventErasableAnonymousID)
	require.NotNil(t, anonymous)
	assert.Nil(t, anonymous["contactId"])
	assert.Equal(t, "vis-erasable-laptop", anonymous["visitorId"])
}

func TestExportEventsPagingLosesNothingAcrossEqualUpdatedAt(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.InitechID)
	whole := readExportEvents(t, c, "", 0)
	require.Subset(t, whole.ids(), []int64{fixtures.EventErasableCustomID, fixtures.EventErasableSentID, fixtures.EventErasableOpenedID, fixtures.EventErasableClickedID},
		"the fixture Workspace has several Events, more than one page of three")
	first, last := whole.rows[0]["updatedAt"], whole.rows[len(whole.rows)-1]["updatedAt"]
	require.Equal(t, first, last, "the fixture rows share one updated_at, so every page edge is a tie")

	seen, _ := pageThrough(func(cursor string, limit int32) exportPage { return readExportEvents(t, c, cursor, limit) }, 3, len(whole.rows)+1)

	assert.Equal(t, whole.ids(), seen, "every row exactly once, in order")
}

func TestExportEventsDeliversAStitchedAnonymousEventAgain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := exportClient(t, env, fixtures.InitechID)
	before := readExportEvents(t, c, "", 0)
	require.Nil(t, before.row(fixtures.EventErasableAnonymousID)["contactId"])

	// test writes: the Identify stitches the anonymous Event, which the stream is asserted to deliver again
	_, err := env.CollectWithKey(t, fixtures.InitechCollectKey).CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorId: "vis-erasable-laptop",
		Email:     collectapi.NewOptNilEmailAddress(fixtures.ContactErasableEmail),
	})
	require.NoError(t, err)

	after := readExportEvents(t, c, before.cursor, 0)
	stitched := after.row(fixtures.EventErasableAnonymousID)
	require.NotNil(t, stitched, "the stitched Event comes again from the cursor taken before")
	assert.NotNil(t, stitched["contactId"])
}

func TestExportEventsDeliversAnAnonymizedSystemEventAgain(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.InitechID)
	before := readExportEvents(t, c, "", 0)
	require.Equal(t, fixtures.EventErasableSentEmail, before.row(fixtures.EventErasableSentID)["email"])

	eraseErasable(t, env)

	after := readExportEvents(t, c, before.cursor, 0)
	sent := after.row(fixtures.EventErasableSentID)
	require.NotNil(t, sent, "the anonymized email.* Event comes again")
	assert.Nil(t, sent["email"])
	assert.Nil(t, after.row(fixtures.EventErasableCustomID), "a deleted Event is not in the stream; the Erasures stream announces it")
}

func TestExportEventsNeedsTheExportReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	for _, scopes := range [][]apitokens.Scope{{}, {apitokens.ScopeContactsRead}, {apitokens.ScopeContactsRead, apitokens.ScopeEventsRead, apitokens.ScopeAuditRead}} {
		c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, scopes...))
		_, err := c.ExportEvents(t.Context(), externalapi.ExportEventsParams{})
		testhelper.ExternalRefusal(t, err, http.StatusForbidden, "scopes %v are refused", scopes)
	}
}

func TestExportEventsAnswers404WithoutTheLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	c := exportClient(t, env, fixtures.InitechID)

	_, err := c.ExportEvents(t.Context(), externalapi.ExportEventsParams{})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExportEventsNeverReadsAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	globex := readExportEvents(t, exportClient(t, env, fixtures.GlobexID), "", 0)
	initech := readExportEvents(t, exportClient(t, env, fixtures.InitechID), "", 0)

	require.NotNil(t, globex.row(fixtures.EventGlobexID))
	assert.Nil(t, initech.row(fixtures.EventGlobexID))
	assert.Nil(t, globex.row(fixtures.EventErasableCustomID))
}

func TestExportEventsRefuseAMalformedCursor(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.InitechID)

	_, err := c.ExportEvents(t.Context(), externalapi.ExportEventsParams{
		Cursor: externalapi.NewOptString("not-a-cursor"),
	})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestEveryExportStreamAnEmptyPageReturnsTheSameCursor(t *testing.T) {
	for _, stream := range allExportStreams {
		t.Run(stream.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := exportClient(t, env, stream.workspaceID)
			first := readExportStream(t, c, stream, "", 0)
			require.NotEmpty(t, first.rows, "the fixtures give the stream rows")

			caughtUp := readExportStream(t, c, stream, first.cursor, 0)

			assert.Empty(t, caughtUp.rows)
			assert.Equal(t, first.cursor, caughtUp.cursor)
		})
	}
}

func TestEveryExportStreamOfASuspendedWorkspaceStillReads(t *testing.T) {
	for _, stream := range allExportStreams {
		t.Run(stream.name, func(t *testing.T) {
			env := testhelper.Setup(t)

			page := readExportStream(t, exportClient(t, env, fixtures.FrozenID), stream, "", 0)

			assert.NotEmpty(t, page.rows)
		})
	}
}

func TestEveryExportStreamOfADeletedWorkspaceDoesNotAuthenticate(t *testing.T) {
	for _, stream := range allExportStreams {
		t.Run(stream.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			c := exportClient(t, env, fixtures.FadingID)
			readExportStream(t, c, stream, "", 0)
			env.DeleteFading(t) // test writes: the live-to-deleted transition is what the test checks

			body, _, err := stream.call(ctx, c, exportParams{})

			assert.Nil(t, body)
			testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
		})
	}
}

// An Event's visitor id is shown with the namespace it is in: the same text of the tracker and of an
// Event source is two visitors (ADR 0236).
func TestExportEventsNamesTheNamespaceOfTheVisitor(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scoped := env.DB.Scoped(fixtures.StarkID)
	const sameID = "same-anonymous-id"
	// test writes: the tracker Visitor of the same text as an Event source Visitor is what the export is asserted to name the namespace of
	require.NoError(t, testhelper.Module[*visitors.Module](env).Collect(ctx, scoped,
		[]visitors.CollectEventInput{{VisitorID: sameID, Action: "Tracker Viewed"}}))
	// test writes: the Events whose visitor id the export is asserted to show with its namespace
	require.NoError(t, testhelper.Module[*eventrecording.Module](env).RecordAnonymous(ctx, scoped, eventrecording.AnonymousInput{
		EventSourceID: fixtures.EventSourceStarkRudderStackID, VisitorID: sameID, Action: "Platform Viewed"}))
	// test writes: the Events whose visitor id the export is asserted to show with its namespace
	require.NoError(t, testhelper.Module[*eventrecording.Module](env).Record(ctx, scoped, []eventrecording.Input{{SubjectID: "s-1", Action: "Contact Viewed"}}))

	page := readExportEvents(t, exportClient(t, env, fixtures.StarkID), "", 0)

	namespaceOf := lo.SliceToMap(page.rows, func(r map[string]any) (any, any) { return r["action"], r["visitorNamespace"] })
	assert.Equal(t, "tracker", namespaceOf["Tracker Viewed"])
	assert.Equal(t, "rudderstack", namespaceOf["Platform Viewed"])
	assert.Contains(t, namespaceOf, "Contact Viewed")
	assert.Nil(t, namespaceOf["Contact Viewed"], "an Event with no visitor has no namespace")
}
