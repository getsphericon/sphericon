package contacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The warnings of a vouched write compare the Contact it saves with the one it found under the lock,
// not with the one its keys resolved to: another write may commit between the two.
func TestAnUpsertWarnsByTheContactItFoundUnderTheLock(t *testing.T) {
	cases := []struct {
		name  string
		meets func(q *ent.ContactScopedUpdateOne)
		write contacts.IntakeInput
		want  []contacts.Warning
	}{
		{
			"the address moved away and the write brings it back",
			func(q *ent.ContactScopedUpdateOne) { q.SetEmail(emailaddress.Address("between.vouch1@example.com")) },
			contacts.IntakeInput{SubjectID: new("vouch-1"), Email: new(fixtures.ContactVouched1Email), VouchedKeys: true},
			[]contacts.Warning{contacts.WarningEmailNotVerified},
		},
		{
			"the confirmed phone was replaced already",
			func(q *ent.ContactScopedUpdateOne) { q.SetPhone("+14155572906") },
			contacts.IntakeInput{SubjectID: new("vouch-1"), Phone: new("+14155572907"), VouchedKeys: true},
			nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			_, stark := vouched(env)
			release := env.HoldOpen(t, stark, func(ts *ent.Scoped) error {
				// test writes: the write committing at the same moment is the race under test
				q := ts.Contact().UpdateOneID(fixtures.ContactVouched1ID)
				tc.meets(q)
				_, err := q.Save(t.Context())
				return err
			})

			var got []contacts.Warning
			errs := env.QueueBehind(t, release, testhelper.Writer{Name: "upsert", Run: func() error {
				// test writes: the vouched write is the operation under test
				out, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), stark, createdvia.API, []contacts.IntakeInput{tc.write})
				if err != nil {
					return err
				}
				got = out.Items[0].Value.Warnings
				return out.Items[0].Err
			}})

			require.NoError(t, errs["upsert"])
			assert.Equal(t, tc.want, got)
		})
	}
}
