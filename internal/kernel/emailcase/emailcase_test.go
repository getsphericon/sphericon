package emailcase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/emailcase"
)

func TestOfTrimsAndLowerCasesAnAddress(t *testing.T) {
	assert.Equal(t, "grace@example.com", emailcase.Of("  Grace@Example.COM\t"))
}

func TestOfPutsTheDomainInASCIIAndStaysTotal(t *testing.T) {
	assert.Equal(t, "anna@xn--e1afmkfd.xn--p1ai", emailcase.Of(" Anna@ПРИМЕР.рф "))
	assert.Equal(t, "not an address", emailcase.Of("  Not An Address "))
}
