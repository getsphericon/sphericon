package organizationname_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/organizationname"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

func TestFromAddressNamesACompanyByTheRegistrableLabelOfItsDomain(t *testing.T) {
	for address, want := range map[string]string{
		"ada@acme.com":            "Acme",
		"ada@mail.acme.co.uk":     "Acme",
		"ada@north-wind.test":     "North-wind",
		"ada@xn--mnchen-3ya.test": "München",
	} {
		name, ok := organizationname.FromAddress(emailaddress.Address(address))

		assert.True(t, ok, address)
		assert.Equal(t, want, name, address)
	}
}

func TestFromAddressNamesNothingWithoutACompanyDomain(t *testing.T) {
	for _, address := range []string{
		"ada@gmail.com",
		"ada@mail.gmail.com",
		"ada@localhost",
		"ada@co.uk",
		"ada@[192.0.2.1]",
	} {
		name, ok := organizationname.FromAddress(emailaddress.Address(address))

		assert.False(t, ok, address)
		assert.Empty(t, name, address)
	}
}

func TestFirstWorkspaceIsNamedByTheCompanyDomain(t *testing.T) {
	name := organizationname.FirstWorkspace("Acme", "ada@mail.acme.com")

	assert.Equal(t, "acme.com", name)
}

func TestFirstWorkspaceIsNamedAfterTheOrganizationWithoutADomainOfItsOwn(t *testing.T) {
	for name, c := range map[string]struct {
		organization string
		address      emailaddress.Address
		want         string
	}{
		"a free mailbox":                    {"Ada's shop", "ada@gmail.com", "Ada's shop workspace"},
		"the Organization named as domain":  {"acme.com", "ada@acme.com", "acme.com workspace"},
		"named as the domain but for case":  {"Acme.com", "ada@acme.com", "Acme.com workspace"},
		"a name that leaves no room for it": {strings.Repeat("é", 100), "ada@gmail.com", strings.Repeat("é", 90) + " workspace"},
	} {
		got := organizationname.FirstWorkspace(c.organization, c.address)

		assert.Equal(t, c.want, got, name)
	}
}
