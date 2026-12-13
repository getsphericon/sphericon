package bad

import (
	"testing"

	"github.com/getsphericon/sphericon/ent"
)

func TestRaw(t *testing.T) {
	c := &ent.Client{}
	c.Tag.Create().SetName("a").SaveX() // want `^rule 10: a test writes a row inline.*; fix: add or change a fixture row \(see internal/AGENTS.md\)`
	c.Tag.CreateBulk(nil)               // want `^rule 10:`
	c.Tag.MapCreateBulk(nil, nil)       // want `^rule 10:`
	c.Tag.Query()
}

func TestScoped(t *testing.T) {
	s := &ent.Scoped{}
	s.Tag().Create().SaveX() // want `^rule 10:`

	// test writes:
	s.Tag().Create().SaveX() // want `^rule 10:`

	// An ordinary comment is not a reason.
	s.Tag().Create().SaveX() // want `^rule 10:`
}

func TestUpdate(t *testing.T) {
	c := &ent.Client{}
	c.Tag.Update()                             // want `^rule 10:`
	c.Tag.UpdateOne(nil).SetName("b").ExecX()  // want `^rule 10:`
	c.Tag.UpdateOneID(1).SetName("b").ExecX()  // want `^rule 10:`
	(&ent.Tag{}).Update().SetName("b").ExecX() // want `^rule 10:`
	(&ent.Scoped{}).Tag().Update()             // want `^rule 10:`
}

func TestDelete(t *testing.T) {
	c := &ent.Client{}
	c.Tag.Delete()                 // want `^rule 10:`
	c.Tag.DeleteOne(nil)           // want `^rule 10:`
	c.Tag.DeleteOneID(1)           // want `^rule 10:`
	(&ent.Scoped{}).Tag().Delete() // want `^rule 10:`
}
