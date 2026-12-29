package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
)

// The contract's OrganizationAuditAction is exactly what the Organization audit log records.
func TestTheContractDeclaresEveryActionTheOrganizationAuditLogRecords(t *testing.T) {
	declared := lo.Map(siteapi.OrganizationAuditAction("").AllValues(), func(a siteapi.OrganizationAuditAction, _ int) string { return string(a) })

	assert.ElementsMatch(t, organizationaudit.Actions, declared)
}
