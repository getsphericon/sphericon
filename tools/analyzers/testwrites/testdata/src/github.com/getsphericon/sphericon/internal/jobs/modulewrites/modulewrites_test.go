package modulewrites_test

import (
	"testing"

	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/infra/devdb"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/tagging"
)

func TestModuleCreate(t *testing.T) {
	m := &tags.Module{}
	_ = m.Create(tags.CreateInput{Name: "a"}) // want `^rule 10: a test writes a row inline`
	_ = m.CreateMany(tags.CreateInput{})      // want `^rule 10:`
	_ = tags.Create(tags.CreateInput{})       // want `^rule 10:`
	_ = m.Rename(1, "b")

	// test writes: the module's Create is the subject
	_ = m.Create(tags.CreateInput{Name: "a"})

	_ = devdb.Create("host=localhost")
}

func TestModuleOfAnotherPackage(t *testing.T) {
	m := &tags.Module{}
	c := &ent.Client{}
	m.Archive(c)    // want `^rule 10: a test writes rows through a module of another package`
	m.Retire(c)     // want `^rule 10: a test writes rows through a module of another package`
	tagging.Tidy(c) // want `^rule 10: a test writes rows through a module of another package`
	m.Count(c)
	tagging.Look(c)

	// test writes: the archive is what the job reads back
	m.Archive(c)
}

func TestAPIOfAnotherHandler(t *testing.T) {
	c := &siteapi.Client{}
	_ = c.SiteTagsCreate(t.Context()) // want `^rule 10: a test writes rows through an API operation another handler serves`
	_ = c.SiteTagsList(t.Context())
	_ = c.SiteTagsCreate(t.Context()) // test writes: the created Tag is what the job picks up
}

// The Telemetry receiver is served outside this repository: a call through its client writes no row of ours.
func TestAnAPIServedOutsideTheRepository(t *testing.T) {
	c := &telemetryapi.Client{}
	_ = c.TelemetryReportsSubmit(t.Context())
}

func TestHarnessHelper(t *testing.T) {
	c := &ent.Client{}
	testhelper.Seed(c) // want `^rule 10: a test writes rows through a helper of the test harness`
	testhelper.Read(c)
}

func TestThroughAnEnterpriseAPI(t *testing.T) {
	c := &serviceapi.Client{}
	_ = c.ServiceHoldsSet(t.Context()) // want `^rule 10: a test writes rows through an API operation another handler serves`
}
