package contacts_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

// stampOf is the transaction that wrote the Contact last.
func stampOf(t *testing.T, env *testhelper.TestEnv, id int64) uint64 {
	t.Helper()
	return env.Unscoped.Contact.GetX(t.Context(), id).WrittenXid
}

// stamped creates a Contact of Acme with a last name and the Tag "kept", in a transaction of its own.
func stamped(t *testing.T, env *testhelper.TestEnv, email string) int64 {
	t.Helper()
	// test writes: the Contact whose stamp is the subject
	created, err := testhelper.Module[*contacts.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), contactsource.Manual,
		contacts.CreateInput{Attributes: contacts.Attributes{Email: new(email), LastName: new("Reed")}, Tags: []string{"kept"}})
	require.NoError(t, err)
	return created.Contact.ID
}

// write is one write of a Contact of Acme.
type write func(ctx context.Context, env *testhelper.TestEnv, id int64) error

func update(in contacts.UpdateInput) write {
	return func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
		in.Origin = contactsource.Manual
		_, err := testhelper.Module[*contacts.Module](env).Update(ctx, env.DB.Scoped(fixtures.AcmeID), id, in)
		return err
	}
}

func applyTag(name string) write {
	return func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
		_, err := testhelper.Module[*contacts.Module](env).ApplyTag(ctx, env.DB.Scoped(fixtures.AcmeID), id, name)
		return err
	}
}

func removeTag(name string) write {
	return func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
		return testhelper.Module[*contacts.Module](env).RemoveTag(ctx, env.DB.Scoped(fixtures.AcmeID), id, name)
	}
}

// A Warehouse feed finds a changed Contact by the transaction that wrote it last (ADR 0417), so every
// change of what it copies of one, its Tags included, moves the stamp.
func TestAChangeOfWhatAFeedCopiesOfAContactStampsIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	for name, change := range map[string]write{
		"corefield":   update(contacts.UpdateInput{Core: contacts.Core{LastName: patch.Set("Okafor")}}),
		"customfield": update(contacts.UpdateInput{CustomFieldEdits: map[string]any{fixtures.CustomFieldAcmePlanKey: "enterprise"}}),
		"tagged":      applyTag("added"),
		"untag":       removeTag("kept"),
		"tagall": func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
			return testhelper.Module[*contacts.Module](env).ApplyTagToAll(ctx, env.DB.Scoped(fixtures.AcmeID), []int64{id}, "added")
		},
		"untagall": func(ctx context.Context, env *testhelper.TestEnv, id int64) error {
			return testhelper.Module[*contacts.Module](env).RemoveTagFromAll(ctx, env.DB.Scoped(fixtures.AcmeID), []int64{id}, "kept")
		},
	} {
		t.Run(name, func(t *testing.T) {
			id := stamped(t, env, name+"@stamp.example.com")
			before := stampOf(t, env, id)

			// test writes: the change whose stamp is the subject
			require.NoError(t, change(t.Context(), env, id))

			after := stampOf(t, env, id)
			assert.Greater(t, after, before)
		})
	}
}

func TestASaveThatChangesNothingKeepsTheStampOfAContact(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	for name, save := range map[string]write{
		"corefield": update(contacts.UpdateInput{Core: contacts.Core{LastName: patch.Set("Reed")}}),
		"tags":      update(contacts.UpdateInput{Tags: patch.Set([]string{"KEPT"})}),
		"empty":     update(contacts.UpdateInput{}),
		"tagged":    applyTag("kept"),
		"untag":     removeTag("never-held"),
	} {
		t.Run(name, func(t *testing.T) {
			id := stamped(t, env, name+"@unchanged.example.com")
			before := stampOf(t, env, id)

			// test writes: the save whose stamp is the subject
			require.NoError(t, save(t.Context(), env, id))

			after := stampOf(t, env, id)
			assert.Equal(t, before, after)
		})
	}
}
