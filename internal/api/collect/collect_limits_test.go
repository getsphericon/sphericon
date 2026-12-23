package collect_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func eventBatch(n int) *collectapi.CollectEventsInput {
	batch := make([]collectapi.CollectEventInput, n)
	for i := range batch {
		batch[i] = collectapi.CollectEventInput{VisitorID: "dev-batch", Action: "view"}
	}
	return &collectapi.CollectEventsInput{Events: batch}
}

func TestCollectEventsBatchIsCappedAt100(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// test writes: collecting a batch at the limit is the operation under test: it is asserted to be accepted
	err := testhelper.CollectEvents(ctx, env.CollectAcme(t), eventBatch(100))
	require.NoError(t, err)

	// ogen validates the decoded body and answers the contract's 400 before a handler runs.
	// test writes: collecting a batch over the limit is the operation under test: its refusal is asserted
	err = testhelper.CollectEvents(ctx, env.CollectAcme(t), eventBatch(101))
	testhelper.CollectRefusal(t, err, http.StatusBadRequest)
}

func TestCollectEventFieldsAreBoundedInLength(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.CollectAcme(t)

	send := func(visitorID, action string) error {
		// test writes: collecting the Event is the operation under test: the bounds of its fields are asserted
		return testhelper.CollectEvents(ctx, c, &collectapi.CollectEventsInput{
			Events: []collectapi.CollectEventInput{{VisitorID: visitorID, Action: action}},
		})
	}
	rejected := func(err error) { t.Helper(); testhelper.CollectRefusal(t, err, http.StatusBadRequest) }

	require.NoError(t, send(strings.Repeat("v", 255), strings.Repeat("a", 255)), "at the limit")
	rejected(send(strings.Repeat("v", 256), "view"))
	rejected(send("dev-1", strings.Repeat("a", 256)))
	rejected(send("", "view"))
	rejected(send("dev-1", ""))
}

func TestCollectIdentifyFieldsAreBoundedInLength(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.CollectAcme(t)

	identify := func(in collectapi.CollectIdentifyInput) error {
		err := c.CollectIdentifyCreate(ctx, &in)
		return err
	}
	rejected := func(err error) { t.Helper(); testhelper.CollectRefusal(t, err, http.StatusBadRequest) }
	require.NoError(t, identify(collectapi.CollectIdentifyInput{
		VisitorID: strings.Repeat("v", 255),
		// 32 characters: a valid number, its digits spaced out.
		Phone:     collectapi.NewOptNilIdentifyPhone(collectapi.IdentifyPhone("+1" + strings.Repeat(" ", 18) + "415 555 0118")),
		SubjectID: collectapi.NewOptNilIdentifySubjectID(collectapi.IdentifySubjectID(strings.Repeat("s", 255))),
	}), "at the limit")

	rejected(identify(collectapi.CollectIdentifyInput{
		VisitorID: strings.Repeat("v", 256),
		SubjectID: collectapi.NewOptNilIdentifySubjectID(collectapi.IdentifySubjectID("crm-1")),
	}))
	rejected(identify(collectapi.CollectIdentifyInput{
		VisitorID: "dev-id", Phone: collectapi.NewOptNilIdentifyPhone(collectapi.IdentifyPhone(strings.Repeat("1", 33))),
	}))
	rejected(identify(collectapi.CollectIdentifyInput{
		VisitorID: "dev-id", SubjectID: collectapi.NewOptNilIdentifySubjectID(collectapi.IdentifySubjectID(strings.Repeat("s", 256))),
	}))
	rejected(identify(collectapi.CollectIdentifyInput{
		VisitorID: "dev-id", Email: collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(strings.Repeat("a", 321-len("@example.com")+1) + "@example.com")),
	}))

	created, err := env.Unscoped.Contact.Query().Where(contact.Phone(strings.Repeat("1", 33))).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, created, "a rejected identify creates no contact")
}
