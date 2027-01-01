package contacts_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// stampOf is the transaction that wrote the Contact last.
func stampOf(t *testing.T, env *testhelper.TestEnv, id int64) uint64 {
	t.Helper()
	return env.Unscoped.Contact.GetX(t.Context(), id).WrittenXid
}

// write is one write of the Contact Alice of Acme, who holds the Tags vip and newsletter.
type write func(ctx context.Context, env *testhelper.TestEnv, id int64) error

func update(in contacts.UpdateInput) write {
	return func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
		in.Origin = createdvia.Manual
		// test writes: the edit is the operation under test: every caller asserts what it does to the stamp
		_, err := testhelper.Module[*contacts.Module](env).Update(ctx, scoped.New(env.DB, fixtures.AcmeID), id, in)
		return err
	}
}

func applyTag(name string) write {
	return func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
		// test writes: the apply is the operation under test: every caller asserts what it does to the stamp
		_, err := testhelper.Module[*contacts.Module](env).ApplyTag(ctx, scoped.New(env.DB, fixtures.AcmeID), id, name)
		return err
	}
}

func removeTag(name string) write {
	return func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
		// test writes: the removal is the operation under test: every caller asserts what it does to the stamp
		return testhelper.Module[*contacts.Module](env).RemoveTag(ctx, scoped.New(env.DB, fixtures.AcmeID), id, name)
	}
}

// A Warehouse feed finds a changed Contact by the transaction that wrote it last (ADR 0417), so every
// change of what it copies of one, its Tags included, moves the stamp. The fixture row holds the
// stamp of the fixtures' load, which the write's own transaction comes after.
func TestAChangeOfWhatAFeedCopiesOfAContactStampsIt(t *testing.T) {
	for name, change := range map[string]write{
		"corefield":   update(contacts.UpdateInput{LastName: patch.Set("Okafor")}),
		"customfield": update(contacts.UpdateInput{CustomFieldEdits: map[string]any{fixtures.CustomFieldAcmePlanKey: "enterprise"}}),
		"tagged":      applyTag(fixtures.TagUnusedName),
		"untag":       removeTag(fixtures.TagVipName),
		"tagall": func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
			return testhelper.Module[*contacts.Module](env).ApplyTagToAll(ctx, scoped.New(env.DB, fixtures.AcmeID), []int64{id}, fixtures.TagUnusedName)
		},
		"untagall": func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
			return testhelper.Module[*contacts.Module](env).RemoveTagFromAll(ctx, scoped.New(env.DB, fixtures.AcmeID), []int64{id}, fixtures.TagVipName)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := stampOf(t, env, fixtures.ContactAliceID)

			// test writes: the change whose stamp is the subject
			require.NoError(t, change(t.Context(), env, fixtures.ContactAliceID))

			after := stampOf(t, env, fixtures.ContactAliceID)
			assert.Greater(t, after, before)
		})
	}
}

func TestASaveThatChangesNothingKeepsTheStampOfAContact(t *testing.T) {
	for name, save := range map[string]write{
		"corefield": update(contacts.UpdateInput{LastName: patch.Set("Smith")}),
		"tags":      update(contacts.UpdateInput{Tags: patch.Set([]string{"VIP", fixtures.TagNewsletterName})}),
		"empty":     update(contacts.UpdateInput{}),
		"tagged":    applyTag(fixtures.TagVipName),
		"untag":     removeTag(fixtures.TagUnusedName),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := stampOf(t, env, fixtures.ContactAliceID)

			// test writes: the save whose stamp is the subject
			require.NoError(t, save(t.Context(), env, fixtures.ContactAliceID))

			after := stampOf(t, env, fixtures.ContactAliceID)
			assert.Equal(t, before, after)
		})
	}
}
