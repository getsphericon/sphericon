package idgen_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/i18n/idgen"
)

func TestNameCapitalizesEveryWordOfTheKey(t *testing.T) {
	assert.Equal(t, "EmailPasswordResetSubject", idgen.Name("email.password_reset.subject"))
	assert.Equal(t, "ErrorsDestinationEmpty", idgen.Name("errors.destination_empty"))
}

func TestGenerateRefusesTwoKeysOfOneName(t *testing.T) {
	_, err := idgen.Generate([]byte(`{"a.b_c": "one", "a_b.c": "two"}`))

	require.ErrorContains(t, err, "ABC")
}
