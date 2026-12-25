package entityaccess_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/getsphericon/sphericon/tools/analyzers/entityaccess"
)

func TestEntityAccess(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), entityaccess.Analyzer,
		"github.com/getsphericon/sphericon/internal/kernel/example",
		"github.com/getsphericon/sphericon/ee/licensekey",
		"github.com/getsphericon/sphericon/tools/example",
		"github.com/getsphericon/sphericon/internal/domain/identity/example",
		"github.com/getsphericon/sphericon/ee/domain/insights/view",
		"github.com/getsphericon/sphericon/internal/infra/events",
		"github.com/getsphericon/sphericon/internal/jobs",
		"github.com/getsphericon/sphericon/internal/mcpserver",
		"github.com/getsphericon/sphericon/internal/api/site",
		"github.com/getsphericon/sphericon/internal/domain/contacts/tags",
		"github.com/getsphericon/sphericon/internal/domain/contacts/widgets",
		"github.com/getsphericon/sphericon/internal/domain/contacts/noimport",
		"github.com/getsphericon/sphericon/internal/domain/contacts/contacts",
		"github.com/getsphericon/sphericon/internal/usecase/tagdeletion",
		"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion",
		"github.com/getsphericon/sphericon/internal/testhelper",
		"github.com/getsphericon/sphericon/e2e",
		"github.com/getsphericon/sphericon/internal/domain/orchestration/automations",
		"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition",
		"github.com/getsphericon/sphericon/ee/api/staff",
		"github.com/getsphericon/sphericon/ee/jobs",
		"github.com/getsphericon/sphericon/internal/commandline/commands",
		"github.com/getsphericon/sphericon/internal/commandline",
		"github.com/getsphericon/sphericon/internal/server")
}
