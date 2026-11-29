package emailcase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/emailcase"
)

func TestOfTrimsAndLowerCasesAnAddress(t *testing.T) {
	assert.Equal(t, "grace@example.com", emailcase.Of("  Grace@Example.COM\t"))
}
