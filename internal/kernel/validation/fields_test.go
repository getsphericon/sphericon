package validation_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
)

var errTooLong = validation.Refuse("test: too long", i18n.ErrorsNameRequired)

func TestFieldsGathersTheRefusalOfEachFieldInTheOrderReported(t *testing.T) {
	_, nameErr := validation.Name("")
	_, emailErr := validation.ParseEmail(fieldname.Email, "not an address")

	form := fieldsOf(t, validation.Fields(emailErr, nil, nameErr))

	assert.Equal(t, []string{"email", "name"}, namesOf(form))
}

func TestFieldsIsNilWhenNothingIsRefused(t *testing.T) {
	assert.NoError(t, validation.Fields(nil, nil))
}

func TestFieldsPassesOnAnErrorThatIsNoRefusal(t *testing.T) {
	broken := errors.New("db down")
	_, nameErr := validation.Name("")

	assert.Equal(t, broken, validation.Fields(nameErr, broken))
}

func TestTheDetailOfOneFailureIsTheFailure(t *testing.T) {
	form := fieldsOf(t, validation.Fields(errTooLong.On(fieldname.Phone)))

	assert.Equal(t, "name is required", form.Detail())
}

// A form that words none of its fields names each refused one by its json name, in the order the
// module reported them.
func TestTheDetailOfAnUnlabelledFormNamesEachFieldByItsName(t *testing.T) {
	form := fieldsOf(t, validation.Fields(
		errTooLong.On(fieldname.Phone), errTooLong.On(fieldname.SubjectID), errTooLong.On(fieldname.Locale),
	))

	assert.Equal(t, "check the phone, subjectId and locale", form.Detail())
}

func TestTheDetailOfALabelledFormNamesEachFieldByItsLabel(t *testing.T) {
	labels := validation.Labels{fieldname.Password: i18n.FieldsPassword, fieldname.Name: i18n.FieldsName}

	form := fieldsOf(t, labels.Fields(errTooLong.On(fieldname.Password), errTooLong.On(fieldname.Name)))

	assert.Equal(t, "check the password and name", form.Detail())
}

func TestTheDetailNamesAFieldItsFormDoesNotLabelByItsName(t *testing.T) {
	labels := validation.Labels{fieldname.Name: i18n.FieldsName}

	form := fieldsOf(t, labels.Fields(errTooLong.On(fieldname.Name), errTooLong.On(fieldname.Phone)))

	assert.Equal(t, "check the name and phone", form.Detail())
}

// The refusals of a field's entries are worded by the field's label, once.
func TestTheDetailNamesTheParentOfNestedFieldsOnce(t *testing.T) {
	labels := validation.Labels{fieldname.SignupItems: i18n.FieldsSignupItems}
	terms := validation.Nested(fieldname.SignupItems, "terms")
	privacy := validation.Nested(fieldname.SignupItems, "privacy")

	form := fieldsOf(t, labels.Fields(errTooLong.On(terms), errTooLong.On(privacy)))

	assert.Equal(t, []string{terms, privacy}, namesOf(form))
	assert.Equal(t, "check the sign-up items", form.Detail())
}

// An item of a list field is named with its index in brackets (ADR 0206), and its refusals, a
// field of an item's own included, are worded by the list's label, once.
func TestTheDetailNamesTheListOfIndexedFieldsOnce(t *testing.T) {
	labels := validation.Labels{fieldname.SignupItems: i18n.FieldsSignupItems}
	first := fieldpath.Index(fieldname.SignupItems, 0)
	nested := validation.Nested(fieldpath.Index(fieldname.SignupItems, 1), fieldname.Name)

	form := fieldsOf(t, labels.Fields(errTooLong.On(first), errTooLong.On(nested)))

	assert.Equal(t, []string{"signupItems[0]", "signupItems[1].name"}, namesOf(form))
	assert.Equal(t, "check the sign-up items", form.Detail())
}

func TestTheDetailNamesNestedFieldsWithoutALabelByTheirNames(t *testing.T) {
	host, port := validation.Nested("params", "host"), validation.Nested("params", "port")

	form := fieldsOf(t, validation.Fields(errTooLong.On(host), errTooLong.On(port)))

	assert.Equal(t, "check the params.host and params.port", form.Detail())
}

// A form gathered into another keeps its fields' labels and their place.
func TestAGatheredFormKeepsItsLabelsAndOrder(t *testing.T) {
	inner := validation.Labels{fieldname.Name: i18n.FieldsName}.Fields(errTooLong.On(fieldname.Name))
	items := validation.Labels{fieldname.SignupItems: i18n.FieldsSignupItems}.
		Fields(errTooLong.On(validation.Nested(fieldname.SignupItems, "terms")))

	form := fieldsOf(t, validation.Fields(inner, items))

	assert.Equal(t, []string{"name", "signupItems.terms"}, namesOf(form))
	assert.Equal(t, "check the name and sign-up items", form.Detail())
}

func TestTwoFailuresOfOneFieldAreListedUnderIt(t *testing.T) {
	form := fieldsOf(t, validation.Fields(errTooLong.On(fieldname.Phone), errTooLong.On(fieldname.Phone)))

	assert.Equal(t, map[string][]string{"phone": {"name is required", "name is required"}}, form.Messages())
	assert.Equal(t, "check the phone", form.Detail())
}

// A field refused again keeps the place of its first refusal, its failures after the earlier ones.
func TestAddListsTheFailuresOfAFieldRefusedAgainUnderItsFirstPlace(t *testing.T) {
	var form validation.FieldsError

	form.Add("doc[0].type", i18n.ID{}, i18n.Raw("unknown type"))
	form.Add("style.textColor", i18n.ID{}, i18n.Raw("not a color"))
	form.Add("doc[0].type", i18n.ID{}, i18n.Raw("still unknown"))

	assert.Equal(t, []string{"doc[0].type", "style.textColor"}, namesOf(&form))
	assert.Equal(t, map[string][]string{
		"doc[0].type":     {"unknown type", "still unknown"},
		"style.textColor": {"not a color"},
	}, form.Messages())
}

// Reasons lists every refused field on a line of its own, in the order reported, by its name with
// its failures: what a report shows a person who has no form to point at.
func TestReasonsListEveryFieldWithItsFailures(t *testing.T) {
	var form validation.FieldsError
	form.Add("doc[0].type", i18n.ID{}, i18n.Raw("Unknown type."))
	form.Add("style.textColor", i18n.ID{}, i18n.Raw("Not a color."))
	form.Add("doc[0].type", i18n.ID{}, i18n.Raw("Still unknown."))

	reasons := form.Reasons()

	assert.Equal(t, "doc[0].type: Unknown type.; Still unknown.\nstyle.textColor: Not a color.", reasons.In(i18n.English))
}

// A form placed under a request field names each of its fields within it, keeps their labels and
// order, and leaves the form it was made from as it was.
func TestUnderNamesEveryFieldWithinTheParent(t *testing.T) {
	labels := validation.Labels{fieldname.Name: i18n.FieldsName}
	inner := fieldsOf(t, labels.Fields(errTooLong.On(fieldname.Name), errTooLong.On(fieldname.Phone)))

	nested := inner.Under(fieldname.Content)

	assert.Equal(t, []string{"content.name", "content.phone"}, namesOf(nested))
	assert.Equal(t, "check the name and content.phone", nested.Detail())
	assert.Equal(t, []string{"name", "phone"}, namesOf(inner))
}

// A refusal of the whole part has no name of its own, and is reported at the request field itself.
func TestUnderPlacesARefusalOfTheWholeAtTheParent(t *testing.T) {
	inner := &validation.FieldsError{}
	inner.Add("", i18n.ID{}, i18n.Raw("these do not fit"))
	inner.Add(fieldname.Name, i18n.ID{}, i18n.Raw("too long"))

	assert.Equal(t, []string{"content", "content.name"}, namesOf(inner.Under(fieldname.Content)))
}

func fieldsOf(t *testing.T, err error) *validation.FieldsError {
	t.Helper()
	form, ok := errors.AsType[*validation.FieldsError](err)
	require.True(t, ok, "a form refusal: %v", err)
	return form
}

func namesOf(form *validation.FieldsError) []string {
	names := make([]string, len(form.Fields))
	for i, f := range form.Fields {
		names[i] = f.Name
	}
	return names
}

func TestAReasonIsWordedUnderItsFieldByItselfAndAsAWholeWithItsSentinel(t *testing.T) {
	err := errTooLong.Reason("actions[1].url", i18n.Raw("url must be an http(s) url"), nil)

	require.ErrorIs(t, err, errTooLong)
	form, ok := errors.AsType[*validation.FieldsError](err)
	require.True(t, ok)
	assert.Equal(t, map[string][]string{"actions[1].url": {"url must be an http(s) url"}}, form.Messages())
	shown, ok := validation.Shown(err)
	require.True(t, ok)
	assert.Equal(t, i18n.T(i18n.ErrorsNameRequired, nil)+": url must be an http(s) url", shown)
}

func TestAReasonSaysAsAWholeWhatItIsGiven(t *testing.T) {
	err := errTooLong.Reason("steps.steps[0]", i18n.Raw("a tag step needs a tag name"), i18n.Raw("invalid step: step s1 (apply_tag): a tag step needs a tag name"))

	form, ok := errors.AsType[*validation.FieldsError](err)
	require.True(t, ok)
	assert.Equal(t, "invalid step: step s1 (apply_tag): a tag step needs a tag name", form.Detail())
	assert.Equal(t, map[string][]string{"steps.steps[0]": {"a tag step needs a tag name"}}, form.Messages())
}
